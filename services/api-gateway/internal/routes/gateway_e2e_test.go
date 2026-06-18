package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/cryptogate/realestate/packages/go-common/response"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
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

	createListing := performJSON(t, mux, http.MethodPost, "/v1/owner/listings", "dev-owner", map[string]any{
		"title":         "Galle Fort Courtyard Home",
		"property_type": "house",
		"sale_or_rent":  "sale",
		"price_lkr":     75000000,
		"district":      "Galle",
		"city":          "Galle",
		"area":          "Fort",
	})
	if createListing.Code != http.StatusCreated {
		t.Fatalf("create listing status = %d, body = %s", createListing.Code, createListing.Body.String())
	}
	listingID := dataString(t, createListing, "id")
	slug := dataString(t, createListing, "slug")

	createMedia := performJSON(t, mux, http.MethodPost, "/v1/owner/listings/"+listingID+"/media", "dev-owner", map[string]any{
		"media_type":   "video",
		"purpose":      "walkthrough_video",
		"content_type": "video/mp4",
		"size_bytes":   72000000,
	})
	if createMedia.Code != http.StatusCreated {
		t.Fatalf("create media status = %d, body = %s", createMedia.Code, createMedia.Body.String())
	}
	videoID := dataString(t, createMedia, "id")

	createJob := performJSON(t, mux, http.MethodPost, "/v1/owner/listings/"+listingID+"/tour-jobs", "dev-owner", map[string]any{
		"video_media_asset_id": videoID,
	})
	if createJob.Code != http.StatusCreated {
		t.Fatalf("create tour job status = %d, body = %s", createJob.Code, createJob.Body.String())
	}
	orderID := nestedString(t, createJob, "payment_order", "id")
	jobStatus := nestedString(t, createJob, "tour_job", "status")
	if jobStatus != statusTourPaymentRequired {
		t.Fatalf("tour job status = %q, want %q", jobStatus, statusTourPaymentRequired)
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
	if len(api.store.paymentTransactions) != 1 {
		t.Fatalf("duplicate webhook created %d transactions, want 1", len(api.store.paymentTransactions))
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
	if dataString(t, approve, "status") != statusApproved {
		t.Fatalf("approved listing status response = %s", approve.Body.String())
	}

	logs := performJSON(t, mux, http.MethodGet, "/v1/admin/audit-logs", "dev-admin", nil)
	if logs.Code != http.StatusOK || !bytes.Contains(logs.Body.Bytes(), []byte("listing.approve")) {
		t.Fatalf("audit log missing approval: status=%d body=%s", logs.Code, logs.Body.String())
	}
}

func TestPublicRateLimitProtectsAnonymousLeadEndpoint(t *testing.T) {
	mux, api := testGateway()
	api.publicLimiter = newRateLimiter(1, time.Minute)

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
