package api

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
	gatewaylogic "github.com/cryptogate/realestate/services/api-gateway/internal/logic/gateway"
	"go.yaml.in/yaml/v3"
)

func TestPublicVisitorFlowWithoutSignup(t *testing.T) {
	mux, _ := testGateway()

	search := performJSON(t, mux, http.MethodGet, "/v1/public/search/listings?district=Colombo", "", nil)
	if search.Code != http.StatusOK {
		t.Fatalf("public search status = %d, body = %s", search.Code, search.Body.String())
	}
	if bytes.Contains(search.Body.Bytes(), []byte("address_private")) {
		t.Fatalf("public search leaked private address: %s", search.Body.String())
	}

	leadBody := map[string]any{
		"name":       "Nimal Perera",
		"phone":      "+94770000000",
		"email":      "nimal@example.com",
		"message":    "Can I visit this weekend?",
		"visitor_id": "visitor-public-1",
		"source":     "property_page",
	}
	lead := performJSON(t, mux, http.MethodPost, "/v1/public/listings/aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa/leads", "", leadBody)
	if lead.Code != http.StatusCreated {
		t.Fatalf("public lead status = %d, body = %s", lead.Code, lead.Body.String())
	}

	ownerLeads := performJSON(t, mux, http.MethodGet, "/v1/owner/leads", "dev-owner", nil)
	if ownerLeads.Code != http.StatusOK {
		t.Fatalf("owner leads status = %d, body = %s", ownerLeads.Code, ownerLeads.Body.String())
	}
	if !bytes.Contains(ownerLeads.Body.Bytes(), []byte("Nimal Perera")) {
		t.Fatalf("owner lead list did not include anonymous lead: %s", ownerLeads.Body.String())
	}

	otherOwner := performJSON(t, mux, http.MethodGet, "/v1/owner/leads", "dev-owner2", nil)
	if otherOwner.Code != http.StatusOK {
		t.Fatalf("other owner leads status = %d, body = %s", otherOwner.Code, otherOwner.Body.String())
	}
	if bytes.Contains(otherOwner.Body.Bytes(), []byte("Nimal Perera")) {
		t.Fatalf("other owner could see lead: %s", otherOwner.Body.String())
	}

	adminNoAuth := performJSON(t, mux, http.MethodGet, "/v1/admin/listings", "", nil)
	if adminNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("admin without auth status = %d, body = %s", adminNoAuth.Code, adminNoAuth.Body.String())
	}
}

func TestOwnerAITourWorkflowPublishesManifestAfterWebhookAndPublish(t *testing.T) {
	mux, api := testGateway()

	CreateListing := performJSON(t, mux, http.MethodPost, "/v1/owner/listings", "dev-owner", map[string]any{
		"title":         "Galle Fort Courtyard Home",
		"property_type": "house",
		"sale_or_rent":  "sale",
		"price_lkr":     75000000,
		"district":      "Galle",
		"city":          "Galle",
		"area":          "Fort",
	})
	if CreateListing.Code != http.StatusCreated {
		t.Fatalf("create listing status = %d, body = %s", CreateListing.Code, CreateListing.Body.String())
	}
	listingID := dataString(t, CreateListing, "id")
	slug := dataString(t, CreateListing, "slug")

	CreateMedia := performJSON(t, mux, http.MethodPost, "/v1/owner/listings/"+listingID+"/media", "dev-owner", map[string]any{
		"media_type":   "video",
		"purpose":      "walkthrough_video",
		"content_type": "video/mp4",
		"size_bytes":   72000000,
	})
	if CreateMedia.Code != http.StatusCreated {
		t.Fatalf("create media status = %d, body = %s", CreateMedia.Code, CreateMedia.Body.String())
	}
	videoID := dataString(t, CreateMedia, "id")

	createJob := performJSON(t, mux, http.MethodPost, "/v1/owner/listings/"+listingID+"/tour-jobs", "dev-owner", map[string]any{
		"video_media_asset_id": videoID,
	})
	if createJob.Code != http.StatusCreated {
		t.Fatalf("create tour job status = %d, body = %s", createJob.Code, createJob.Body.String())
	}
	orderID := nestedString(t, createJob, "payment_order", "id")
	jobStatus := nestedString(t, createJob, "tour_job", "status")
	if jobStatus != gatewaylogic.StatusTourPaymentRequired {
		t.Fatalf("tour job status = %q, want %q", jobStatus, gatewaylogic.StatusTourPaymentRequired)
	}

	checkout := performJSON(t, mux, http.MethodPost, "/v1/owner/payments/orders/"+orderID+"/checkout", "dev-owner", map[string]any{})
	if checkout.Code != http.StatusOK {
		t.Fatalf("checkout status = %d, body = %s", checkout.Code, checkout.Body.String())
	}

	webhook := performJSON(t, mux, http.MethodPost, "/v1/webhooks/mock-payment", "", map[string]any{
		"provider_event_id":   "evt-ai-tour-1",
		"provider_payment_id": "pay-ai-tour-1",
		"order_id":            orderID,
		"status":              "success",
	})
	if webhook.Code != http.StatusOK {
		t.Fatalf("webhook status = %d, body = %s", webhook.Code, webhook.Body.String())
	}

	unpublishedManifest := performJSON(t, mux, http.MethodGet, "/v1/public/tours/"+slug+"-tour/manifest", "", nil)
	if unpublishedManifest.Code != http.StatusNotFound {
		t.Fatalf("unpublished manifest status = %d, body = %s", unpublishedManifest.Code, unpublishedManifest.Body.String())
	}

	publishListing := performJSON(t, mux, http.MethodPost, "/v1/owner/listings/"+listingID+"/publish", "dev-owner", map[string]any{})
	if publishListing.Code != http.StatusOK {
		t.Fatalf("publish listing status = %d, body = %s", publishListing.Code, publishListing.Body.String())
	}

	manifest := performJSON(t, mux, http.MethodGet, "/v1/public/tours/"+slug+"-tour/manifest", "", nil)
	if manifest.Code != http.StatusOK {
		t.Fatalf("published manifest status = %d, body = %s", manifest.Code, manifest.Body.String())
	}
	if !bytes.Contains(manifest.Body.Bytes(), []byte("gaussian_splat")) {
		t.Fatalf("manifest missing generated asset: %s", manifest.Body.String())
	}

	duplicate := performJSON(t, mux, http.MethodPost, "/v1/webhooks/mock-payment", "", map[string]any{
		"provider_event_id":   "evt-ai-tour-1",
		"provider_payment_id": "pay-ai-tour-1",
		"order_id":            orderID,
		"status":              "success",
	})
	if duplicate.Code != http.StatusOK || !bytes.Contains(duplicate.Body.Bytes(), []byte(`"duplicate":true`)) {
		t.Fatalf("duplicate webhook not idempotent: status=%d body=%s", duplicate.Code, duplicate.Body.String())
	}
	if len(api.gatewayRuntime.PaymentTransactions) != 1 {
		t.Fatalf("duplicate webhook created %d transactions, want 1", len(api.gatewayRuntime.PaymentTransactions))
	}
}

func TestOwnerIsolationAndAdminAudit(t *testing.T) {
	mux, _ := testGateway()

	forbidden := performJSON(t, mux, http.MethodGet, "/v1/owner/listings/aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "dev-owner2", nil)
	if forbidden.Code != http.StatusForbidden {
		t.Fatalf("other owner listing access status = %d, body = %s", forbidden.Code, forbidden.Body.String())
	}

	approve := performJSON(t, mux, http.MethodPost, "/v1/admin/listings/bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb/approve", "dev-admin", map[string]any{})
	if approve.Code != http.StatusOK {
		t.Fatalf("admin approve status = %d, body = %s", approve.Code, approve.Body.String())
	}
	if dataString(t, approve, "status") != gatewaylogic.StatusApproved {
		t.Fatalf("approved listing status response = %s", approve.Body.String())
	}

	logs := performJSON(t, mux, http.MethodGet, "/v1/admin/audit-logs", "dev-admin", nil)
	if logs.Code != http.StatusOK || !bytes.Contains(logs.Body.Bytes(), []byte("listing.approve")) {
		t.Fatalf("audit log missing approval: status=%d body=%s", logs.Code, logs.Body.String())
	}
}

func TestPublicRateLimitProtectsAnonymousLeadEndpoint(t *testing.T) {
	mux, api := testGateway()
	api.limiters[TrafficPublicWrite] = newRateLimiter(1, time.Minute)

	body := map[string]any{
		"name":    "Rate Limited Visitor",
		"phone":   "+94771111111",
		"message": "First request should pass.",
	}
	first := performJSON(t, mux, http.MethodPost, "/v1/public/listings/aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa/leads", "", body)
	if first.Code != http.StatusCreated {
		t.Fatalf("first lead status = %d, body = %s", first.Code, first.Body.String())
	}
	second := performJSON(t, mux, http.MethodPost, "/v1/public/listings/aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa/leads", "", body)
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second lead status = %d, want 429, body = %s", second.Code, second.Body.String())
	}
}

func TestRouteCatalogDeclaresPolicyForEveryEndpoint(t *testing.T) {
	api := NewAPI(gatewayauth.MockVerifier{})
	descriptors := api.RouteDescriptors()
	if len(descriptors) != 63 {
		t.Fatalf("route count = %d, want 63", len(descriptors))
	}

	seenNames := make(map[string]struct{}, len(descriptors))
	seenPatterns := make(map[string]struct{}, len(descriptors))
	for _, descriptor := range descriptors {
		if descriptor.Name == "" || descriptor.Method == "" || descriptor.Path == "" || descriptor.OwnerService == "" {
			t.Fatalf("route has incomplete ownership metadata: %+v", descriptor)
		}
		if descriptor.TrafficClass == TrafficUnmetered {
			t.Fatalf("route bypasses traffic policy: %+v", descriptor)
		}
		if descriptor.Timeout <= 0 {
			t.Fatalf("route has no timeout: %+v", descriptor)
		}
		if descriptor.Method != http.MethodGet && descriptor.MaxBodyBytes <= 0 {
			t.Fatalf("mutating route has no body limit: %+v", descriptor)
		}
		if _, exists := seenNames[descriptor.Name]; exists {
			t.Fatalf("duplicate route name %q", descriptor.Name)
		}
		seenNames[descriptor.Name] = struct{}{}
		pattern := descriptor.Method + " " + descriptor.Path
		if _, exists := seenPatterns[pattern]; exists {
			t.Fatalf("duplicate route pattern %q", pattern)
		}
		seenPatterns[pattern] = struct{}{}
	}
}

func TestRateLimiterDoesNotTrustForwardedHeadersByDefault(t *testing.T) {
	api := NewAPI(gatewayauth.MockVerifier{})
	req := httptest.NewRequest(http.MethodGet, "/v1/public/listings", nil)
	req.RemoteAddr = "203.0.113.8:4567"
	req.Header.Set("X-Forwarded-For", "198.51.100.20")
	if got := api.sourceIP(req); got != "203.0.113.8" {
		t.Fatalf("source IP = %q, want direct peer", got)
	}

	api.trustProxyHeaders = true
	api.trustedProxyNets = parseTrustedProxyCIDRs("203.0.113.8/32")
	if got := api.sourceIP(req); got != "198.51.100.20" {
		t.Fatalf("trusted proxy source IP = %q, want forwarded source", got)
	}

	api.trustedProxyNets = parseTrustedProxyCIDRs("192.0.2.0/24")
	if got := api.sourceIP(req); got != "203.0.113.8" {
		t.Fatalf("untrusted peer source IP = %q, want direct peer", got)
	}
}

func TestWebhookHMACRejectsSpoofingAndReplay(t *testing.T) {
	api := NewAPI(gatewayauth.MockVerifier{})
	api.environment = "production"
	api.webhookSecret = []byte("test-webhook-secret")
	api.webhookTolerance = 5 * time.Minute
	handler := api.requireWebhookSignature(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	body := []byte(`{"order_id":"order-1"}`)

	request := func(timestamp int64, signature string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/mock-payment", bytes.NewReader(body))
		req.Header.Set("X-Webhook-Timestamp", strconv.FormatInt(timestamp, 10))
		req.Header.Set("X-Webhook-Signature", signature)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		return rr
	}

	now := time.Now().Unix()
	mac := hmac.New(sha256.New, api.webhookSecret)
	_, _ = mac.Write([]byte(strconv.FormatInt(now, 10) + "."))
	_, _ = mac.Write(body)
	valid := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if rr := request(now, valid); rr.Code != http.StatusNoContent {
		t.Fatalf("valid signature status = %d, body = %s", rr.Code, rr.Body.String())
	}
	if rr := request(now, "sha256=00"); rr.Code != http.StatusUnauthorized {
		t.Fatalf("spoofed signature status = %d, want 401", rr.Code)
	}
	if rr := request(now-600, valid); rr.Code != http.StatusUnauthorized {
		t.Fatalf("replayed signature status = %d, want 401", rr.Code)
	}
}

func TestWebhookHMACFailsClosedWithoutProductionSecret(t *testing.T) {
	api := NewAPI(gatewayauth.MockVerifier{})
	api.environment = "production"
	api.webhookSecret = nil
	handler := api.requireWebhookSignature(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("misconfigured production webhook reached handler")
	}))

	req := httptest.NewRequest(http.MethodPost, "/v1/webhooks/mock-payment", strings.NewReader(`{"order_id":"order-1"}`))
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rr.Code)
	}
}

func TestConcurrencyLimiterShedsExcessWork(t *testing.T) {
	api := NewAPI(gatewayauth.MockVerifier{})
	api.concurrency[TrafficPublicRead] = newConcurrencyLimiter(1)
	limiter := api.concurrency[TrafficPublicRead]
	if !limiter.tryAcquire() {
		t.Fatal("could not reserve the only concurrency permit")
	}
	defer limiter.release()

	handler := api.limitConcurrency(TrafficPublicRead, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("overloaded request reached handler")
	}))
	req := httptest.NewRequest(http.MethodGet, "/v1/public/listings", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", rr.Code)
	}
	if got := rr.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q", got)
	}
}

func TestRateLimiterBoundsUnknownClientKeys(t *testing.T) {
	limiter := newRateLimiter(10, time.Minute)
	limiter.maxKeysPerShard = 1
	firstKey := "client-a"
	shardIndex := rateLimitShard(firstKey)
	secondKey := ""
	for index := 0; index < 10000; index++ {
		candidate := fmt.Sprintf("client-%d", index)
		if candidate != firstKey && rateLimitShard(candidate) == shardIndex {
			secondKey = candidate
			break
		}
	}
	if secondKey == "" {
		t.Fatal("could not find keys in the same limiter shard")
	}

	limiter.take(firstKey, time.Now().UTC())
	limiter.take(secondKey, time.Now().UTC())
	shard := &limiter.shards[shardIndex]
	if _, ok := shard.counters[overflowRateLimitKey]; !ok {
		t.Fatalf("unseen key did not use bounded overflow quota: %+v", shard.counters)
	}
	if len(shard.counters) > limiter.maxKeysPerShard+1 {
		t.Fatalf("limiter shard grew beyond its bounded key budget: %d", len(shard.counters))
	}
}

func TestOpenAPIContainsEveryCatalogOperationAndPolicy(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "contracts", "http", "openapi.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read OpenAPI contract: %v", err)
	}
	var document struct {
		OpenAPI string                    `yaml:"openapi"`
		Paths   map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &document); err != nil {
		t.Fatalf("parse OpenAPI YAML: %v", err)
	}
	if document.OpenAPI != "3.1.1" {
		t.Fatalf("OpenAPI version = %q", document.OpenAPI)
	}

	operations := make(map[string]string)
	currentPath := ""
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			currentPath = strings.TrimSuffix(strings.TrimSpace(line), ":")
			continue
		}
		trimmed := strings.TrimSpace(line)
		for _, method := range []string{"get", "post", "put", "patch", "delete", "head", "options"} {
			if currentPath != "" && strings.HasPrefix(line, "    "+method+":") {
				operations[strings.ToUpper(method)+" "+currentPath] = trimmed
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan OpenAPI contract: %v", err)
	}

	descriptors := NewAPI(gatewayauth.MockVerifier{}).RouteDescriptors()
	if len(operations) != len(descriptors) {
		t.Fatalf("OpenAPI operations = %d, route descriptors = %d", len(operations), len(descriptors))
	}
	for _, descriptor := range descriptors {
		key := descriptor.Method + " " + descriptor.Path
		operation, ok := operations[key]
		if !ok {
			t.Fatalf("OpenAPI missing %s", key)
		}
		for _, metadata := range []string{
			"x-route-name: " + descriptor.Name,
			"x-owner-service: " + descriptor.OwnerService,
			"x-auth-mode: " + string(descriptor.Auth),
			"x-traffic-class: " + string(descriptor.TrafficClass),
		} {
			if !strings.Contains(operation, metadata) {
				t.Fatalf("OpenAPI %s missing metadata %q: %s", key, metadata, operation)
			}
		}
		idempotencyMetadata := "x-idempotency-required: " + fmt.Sprintf("%t", descriptor.IdempotencyRequired)
		isMutation := descriptor.Method != http.MethodGet && descriptor.Method != http.MethodHead && descriptor.Method != http.MethodOptions
		if isMutation && !strings.Contains(operation, idempotencyMetadata) {
			t.Fatalf("OpenAPI %s missing metadata %q: %s", key, idempotencyMetadata, operation)
		}
	}
}

func TestCapacityModelCoversEveryRoute(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "contracts", "http", "capacity.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read capacity model: %v", err)
	}
	var model struct {
		Model struct {
			EdgePeakClassMix   map[string]float64 `json:"edge_peak_class_mix"`
			OriginPeakClassMix map[string]float64 `json:"origin_peak_class_mix"`
		} `json:"model"`
		Classes map[string]struct {
			P95MS          int `json:"p95_ms"`
			P99MS          int `json:"p99_ms"`
			TimeoutMS      int `json:"timeout_ms"`
			MaxBodyBytes   int `json:"max_body_bytes"`
			QuotaPerMinute int `json:"quota_per_minute"`
			MaxConcurrency int `json:"max_concurrency"`
		} `json:"classes"`
		Routes map[string]struct {
			Class         TrafficClass `json:"class"`
			SustainedRPS  int          `json:"sustained_rps"`
			PeakRPS       int          `json:"peak_rps"`
			OriginPeakRPS int          `json:"origin_peak_rps"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(raw, &model); err != nil {
		t.Fatalf("parse capacity model: %v", err)
	}

	descriptors := NewAPI(gatewayauth.MockVerifier{}).RouteDescriptors()
	if len(model.Routes) != len(descriptors) {
		t.Fatalf("capacity routes = %d, descriptors = %d", len(model.Routes), len(descriptors))
	}
	for _, descriptor := range descriptors {
		capacity, ok := model.Routes[descriptor.Name]
		if !ok {
			t.Fatalf("capacity model missing route %q", descriptor.Name)
		}
		if capacity.Class != descriptor.TrafficClass {
			t.Fatalf("route %q capacity class = %q, catalog = %q", descriptor.Name, capacity.Class, descriptor.TrafficClass)
		}
		if capacity.SustainedRPS <= 0 || capacity.PeakRPS < capacity.SustainedRPS || capacity.OriginPeakRPS > capacity.PeakRPS {
			t.Fatalf("route %q has invalid capacity: %+v", descriptor.Name, capacity)
		}
		class, ok := model.Classes[string(capacity.Class)]
		if !ok || class.P95MS <= 0 || class.P99MS < class.P95MS || class.QuotaPerMinute <= 0 || class.MaxConcurrency <= 0 {
			t.Fatalf("route %q has invalid class SLO: %+v", descriptor.Name, class)
		}
		if descriptor.Timeout.Milliseconds() != int64(class.TimeoutMS) || descriptor.MaxBodyBytes > int64(class.MaxBodyBytes) {
			t.Fatalf("route %q runtime bounds drifted from capacity contract: route=%+v class=%+v", descriptor.Name, descriptor, class)
		}
	}
	for mixName, mix := range map[string]map[string]float64{"edge": model.Model.EdgePeakClassMix, "origin": model.Model.OriginPeakClassMix} {
		total := 0.0
		for className := range model.Classes {
			weight, ok := mix[className]
			if !ok || weight <= 0 {
				t.Fatalf("%s class mix missing %q", mixName, className)
			}
			total += weight
		}
		if total < 0.999 || total > 1.001 {
			t.Fatalf("%s class mix sums to %f, want 1", mixName, total)
		}
	}
}

func TestMutationRoutesRequireValidIdempotencyKeys(t *testing.T) {
	mux, _ := testGateway()

	request := httptest.NewRequest(http.MethodPost, "/v1/owner/listings", strings.NewReader(`{"title":"test"}`))
	request.Header.Set("Authorization", "Bearer dev-owner")
	request.Header.Set("Content-Type", "application/json")
	responseRecorder := httptest.NewRecorder()
	mux.ServeHTTP(responseRecorder, request)
	if responseRecorder.Code != http.StatusBadRequest || !strings.Contains(responseRecorder.Body.String(), "IDEMPOTENCY_KEY_REQUIRED") {
		t.Fatalf("missing key response = %d %s", responseRecorder.Code, responseRecorder.Body.String())
	}

	request = httptest.NewRequest(http.MethodPost, "/v1/owner/listings", strings.NewReader(`{"title":"test"}`))
	request.Header.Set("Authorization", "Bearer dev-owner")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "invalid key with spaces")
	responseRecorder = httptest.NewRecorder()
	mux.ServeHTTP(responseRecorder, request)
	if responseRecorder.Code != http.StatusBadRequest || !strings.Contains(responseRecorder.Body.String(), "IDEMPOTENCY_KEY_INVALID") {
		t.Fatalf("invalid key response = %d %s", responseRecorder.Code, responseRecorder.Body.String())
	}
}

func TestCachePolicySeparatesPublicSuccessFromErrorsAndPrivateData(t *testing.T) {
	mux, _ := testGateway()

	public := performJSON(t, mux, http.MethodGet, "/v1/public/listings", "", nil)
	if got := public.Header().Get("Cache-Control"); got != "public, max-age=30, stale-while-revalidate=60" {
		t.Fatalf("public cache policy = %q", got)
	}

	notFound := performJSON(t, mux, http.MethodGet, "/v1/public/listings/does-not-exist", "", nil)
	if got := notFound.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("public error cache policy = %q", got)
	}

	private := performJSON(t, mux, http.MethodGet, "/v1/owner/listings", "dev-owner", nil)
	if got := private.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("private cache policy = %q", got)
	}

	unauthorized := performJSON(t, mux, http.MethodGet, "/v1/owner/listings", "", nil)
	if got := unauthorized.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("policy-generated error cache policy = %q", got)
	}
}

func testGateway() (*http.ServeMux, *API) {
	mux := http.NewServeMux()
	api := Register(mux, gatewayauth.MockVerifier{})
	return mux, api
}

func performJSON(t *testing.T, handler http.Handler, method string, path string, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var rawBody []byte
	if body != nil {
		var err error
		rawBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(rawBody))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions {
		digest := sha256.Sum256([]byte(token + "\n" + method + "\n" + path + "\n" + string(rawBody)))
		req.Header.Set("Idempotency-Key", fmt.Sprintf("test-%x", digest[:16]))
	}
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	return rr
}

func dataString(t *testing.T, rr *httptest.ResponseRecorder, key string) string {
	t.Helper()
	env := decodeEnvelope(t, rr)
	data, ok := env.Data.(map[string]any)
	if !ok {
		t.Fatalf("data was %T, want object: %s", env.Data, rr.Body.String())
	}
	value, _ := data[key].(string)
	if value == "" {
		t.Fatalf("missing data.%s in %s", key, rr.Body.String())
	}
	return value
}

func nestedString(t *testing.T, rr *httptest.ResponseRecorder, objectKey string, key string) string {
	t.Helper()
	env := decodeEnvelope(t, rr)
	data, ok := env.Data.(map[string]any)
	if !ok {
		t.Fatalf("data was %T, want object: %s", env.Data, rr.Body.String())
	}
	nested, ok := data[objectKey].(map[string]any)
	if !ok {
		t.Fatalf("data.%s was %T, want object: %s", objectKey, data[objectKey], rr.Body.String())
	}
	value, _ := nested[key].(string)
	if value == "" {
		t.Fatalf("missing data.%s.%s in %s", objectKey, key, rr.Body.String())
	}
	return value
}

func decodeEnvelope(t *testing.T, rr *httptest.ResponseRecorder) response.Envelope {
	t.Helper()
	var env response.Envelope
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode envelope: %v body=%s", err, rr.Body.String())
	}
	return env
}
