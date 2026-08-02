package architecture_test

import (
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
		assertHasProductionGo(t, filepath.Join(serviceRoot, "internal", "logic"))
		assertHasProductionGo(t, filepath.Join(serviceRoot, "internal", "db"))
		for _, task := range tasks {
			for _, part := range []string{"dto", "handlers", "routes"} {
				assertHasProductionGo(t, filepath.Join(serviceRoot, "internal", "api", task, part))
			}
		}
		assertAPIDoesNotImportDB(t, filepath.Join(serviceRoot, "internal", "api"))
	}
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
