package architecture_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var apiTasks = map[string][]string{
	"admin-service":         {"admin_audit_logs", "admin_listings", "admin_payments", "admin_tour_jobs", "admin_users", "admin_verification"},
	"analytics-service":     {"admin_analytics_overview", "owner_listing_analytics", "public_events"},
	"api-gateway":           {"admin_console", "owner_listings_media", "owner_payments_tours", "owner_verification_leads_analytics", "payment_webhooks", "public_visitors", "system"},
	"lead-service":          {"owner_leads", "public_leads"},
	"listing-service":       {"owner_listings", "public_listings"},
	"media-service":         {"media_assets", "upload_sessions"},
	"notification-service":  {"process_notifications"},
	"payment-service":       {"owner_invoices", "owner_payment_orders", "payment_webhooks"},
	"search-service":        {"public_listing_search"},
	"tour-service":          {"owner_tour_jobs", "owner_tours", "public_tours"},
	"user-service":          {"admin_users", "auth_users", "buyer_profiles", "owner_profiles"},
	"verification-service":  {"admin_verification", "owner_verification", "public_trust_scores"},
	"walking-point-service": {"owner_tour_graph"},
}

func TestServicesUseAPILogicDBBoundaries(t *testing.T) {
	root := repositoryRoot(t)
	servicesRoot := filepath.Join(root, "services")

	entries, err := os.ReadDir(servicesRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		serviceRoot := filepath.Join(servicesRoot, entry.Name())
		for _, legacy := range []string{"httpapi", "repository", "routes", "worker"} {
			assertNoProductionGo(t, filepath.Join(serviceRoot, "internal", legacy))
		}
	}

	for service, tasks := range apiTasks {
		serviceRoot := filepath.Join(servicesRoot, service)
		for _, task := range tasks {
			apiRoot := filepath.Join(serviceRoot, "internal", "api", task)
			logicRoot := filepath.Join(serviceRoot, "internal", "logic", task)
			dataRoot := filepath.Join(serviceRoot, "internal", "db", "queries", task)
			for _, part := range []string{"dto", "handlers", "routes"} {
				assertHasProductionGo(t, filepath.Join(apiRoot, part))
			}
			assertHasProductionGo(t, logicRoot)
			assertHasProductionGo(t, dataRoot)
			assertAPINamedFiles(t, task, apiRoot, logicRoot, dataRoot)
			assertSliceManifest(t, service, task, apiRoot)
			assertDoesNotImport(t, logicRoot, "/internal/api/", `"net/http"`)
			assertDoesNotImport(t, dataRoot, "/internal/api/", `"net/http"`)
		}
		assertAPIDoesNotImportDB(t, filepath.Join(serviceRoot, "internal", "api"))
	}
}

func TestServiceTreesContainNoMigrations(t *testing.T) {
	servicesRoot := filepath.Join(repositoryRoot(t), "services")
	_ = filepath.WalkDir(servicesRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		name := strings.ToLower(entry.Name())
		if entry.IsDir() && (name == "migration" || name == "migrations") {
			t.Errorf("migration directory must be repository-level, not service-owned: %s", path)
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(name, ".sql") {
			t.Errorf("SQL migration/source file must not live in a service tree: %s", path)
		}
		return nil
	})
}

func TestServiceGoFilesAvoidGenericBasenames(t *testing.T) {
	banned := map[string]struct{}{}
	for _, name := range []string{
		"main.go", "api.go", "model.go", "models.go", "service.go", "services.go",
		"handler.go", "handlers.go", "route.go", "routes.go", "request.go", "requests.go",
		"response.go", "responses.go", "postgres.go", "query.go", "queries.go", "transport.go",
		"store.go", "input.go", "inputs.go", "output.go", "outputs.go", "types.go", "dto.go",
		"logic.go", "repository.go",
	} {
		banned[name] = struct{}{}
	}

	servicesRoot := filepath.Join(repositoryRoot(t), "services")
	_ = filepath.WalkDir(servicesRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".go") {
			return nil
		}
		if _, exists := banned[strings.ToLower(entry.Name())]; exists {
			t.Errorf("generic Go filename is prohibited; use the API/capability name: %s", path)
		}
		return nil
	})
}

func assertAPINamedFiles(t *testing.T, apiName string, roots ...string) {
	t.Helper()
	prefix := apiName + "_"
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				t.Fatal(err)
			}
			if entry.IsDir() {
				return nil
			}
			name := strings.ToLower(entry.Name())
			if (strings.HasSuffix(name, ".go") || strings.HasSuffix(name, ".json")) && !strings.HasPrefix(name, prefix) {
				t.Errorf("file in API slice %q must start with %q: %s", apiName, prefix, path)
			}
			return nil
		})
	}
}

func assertSliceManifest(t *testing.T, service, apiName, apiRoot string) {
	t.Helper()
	manifestPath := filepath.Join(apiRoot, apiName+"_slice.json")
	payload, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Errorf("read API slice manifest %s: %v", manifestPath, err)
		return
	}
	var manifest struct {
		SchemaVersion int               `json:"schema_version"`
		Service       string            `json:"service"`
		API           string            `json:"api"`
		Layers        map[string]string `json:"layers"`
	}
	if err := json.Unmarshal(payload, &manifest); err != nil {
		t.Errorf("parse API slice manifest %s: %v", manifestPath, err)
		return
	}
	expected := map[string]string{
		"transport": fmt.Sprintf("internal/api/%s", apiName),
		"logic":     fmt.Sprintf("internal/logic/%s", apiName),
		"data":      fmt.Sprintf("internal/db/queries/%s", apiName),
	}
	if manifest.SchemaVersion != 1 || manifest.Service != service || manifest.API != apiName {
		t.Errorf("incorrect identity in API slice manifest %s", manifestPath)
	}
	for layer, path := range expected {
		if manifest.Layers[layer] != path {
			t.Errorf("API slice manifest %s has %s=%q, want %q", manifestPath, layer, manifest.Layers[layer], path)
		}
	}
}

func assertDoesNotImport(t *testing.T, root string, forbidden ...string) {
	t.Helper()
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		payload, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatal(readErr)
		}
		for _, fragment := range forbidden {
			if strings.Contains(string(payload), fragment) {
				t.Errorf("forbidden dependency %q in %s", fragment, path)
			}
		}
		return nil
	})
}

func assertAPIDoesNotImportDB(t *testing.T, root string) {
	t.Helper()
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		payload, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatal(readErr)
		}
		source := string(payload)
		if strings.Contains(source, "/internal/db/") || strings.Contains(source, `"database/sql"`) {
			t.Errorf("API layer imports database implementation: %s", path)
		}
		return nil
	})
}

func assertNoProductionGo(t *testing.T, root string) {
	t.Helper()
	if hasProductionGo(t, root) {
		t.Errorf("legacy package still contains production Go: %s", root)
	}
}

func assertHasProductionGo(t *testing.T, root string) {
	t.Helper()
	if !hasProductionGo(t, root) {
		t.Errorf("expected production Go under %s", root)
	}
}

func hasProductionGo(t *testing.T, root string) bool {
	t.Helper()
	found := false
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return filepath.SkipDir
		}
		if err != nil {
			t.Fatal(err)
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			found = true
		}
		return nil
	})
	return found
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate test source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}
