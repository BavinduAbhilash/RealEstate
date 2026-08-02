package database

import (
	"os"
	"strings"
	"testing"
)

func TestRootMigrationContainsBackendGoalSchemasTablesAndIndexes(t *testing.T) {
	raw, err := os.ReadFile("../../../migrations/000001_init.up.sql")
	if err != nil {
		t.Fatalf("read root migration: %v", err)
	}
	sql := strings.ToLower(string(raw))

	required := []string{
		"create schema if not exists app_user",
		"create schema if not exists listing",
		"create schema if not exists media",
		"create schema if not exists verification",
		"create schema if not exists payment",
		"create schema if not exists tour",
		"create schema if not exists reconstruction",
		"create schema if not exists ai",
		"create schema if not exists lead",
		"create schema if not exists analytics",
		"create schema if not exists admin",
		"create schema if not exists notification",
		"app_user.users",
		"app_user.roles",
		"app_user.user_roles",
		"app_user.owner_profiles",
		"app_user.buyer_profiles",
		"listing.properties",
		"listing.property_translations",
		"listing.property_locations",
		"listing.property_features",
		"media.media_assets",
		"media.upload_sessions",
		"verification.owner_verifications",
		"verification.property_documents",
		"verification.property_trust_scores",
		"payment.payment_orders",
		"payment.payment_transactions",
		"payment.payment_webhook_events",
		"payment.invoices",
		"payment.invoice_items",
		"payment.refunds",
		"payment.seller_credits",
		"tour.tours",
		"tour.tour_jobs",
		"tour.tour_assets",
		"tour.tour_rooms",
		"tour.tour_nodes",
		"tour.tour_node_edges",
		"tour.tour_hotspots",
		"reconstruction.provider_jobs",
		"ai.ai_jobs",
		"ai.generated_metadata",
		"lead.leads",
		"lead.lead_messages",
		"analytics.events",
		"analytics.daily_property_stats",
		"admin.admin_reviews",
		"admin.audit_logs",
		"notification.outbox",
		"notification.event_outbox",
		"idx_listing_properties_status",
		"idx_listing_locations_public",
		"idx_tour_jobs_status",
		"idx_payment_orders_status",
		"idx_payment_webhook_provider_event",
		"idx_leads_owner",
		"idx_analytics_stats_property_date",
		"idx_notification_event_outbox_status",
		"idx_notification_event_outbox_available",
	}

	for _, needle := range required {
		if !strings.Contains(sql, needle) {
			t.Fatalf("root migration missing %q", needle)
		}
	}

	for _, role := range []string{"owner", "buyer", "admin", "super_admin", "agent", "photographer", "legal_reviewer"} {
		if !strings.Contains(sql, "'"+role+"'") {
			t.Fatalf("root migration missing seeded role %q", role)
		}
	}
}

func TestIncrementalMigrationsContainGatewayReliabilityAndTrafficIndexes(t *testing.T) {
	paths := []string{
		"../../../migrations/000002_api_gateway_core.up.sql",
		"../../../migrations/000003_api_reliability.up.sql",
		"../../../migrations/000004_high_traffic_indexes.up.sql",
	}
	var combined strings.Builder
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read migration %s: %v", path, err)
		}
		combined.Write(raw)
		combined.WriteByte('\n')
	}
	sql := strings.ToLower(combined.String())
	required := []string{
		"api_gateway.rate_limit_policies",
		"api_gateway.request_logs",
		"api_gateway.idempotency_keys",
		"api_gateway.replay_protection",
		"api_gateway.trusted_service_clients",
		"api_gateway.service_auth_audit",
		"notification.inbox_events",
		"brin_api_gateway_request_logs_created",
		"idx_listing_published_feed",
		"idx_tour_jobs_worker_claim",
		"idx_payment_orders_pending",
		"idx_leads_owner_status_created",
		"brin_analytics_events_created",
		"idx_notification_event_outbox_claim",
	}
	for _, needle := range required {
		if !strings.Contains(sql, needle) {
			t.Fatalf("incremental migrations missing %q", needle)
		}
	}

	for _, forbidden := range []string{"raw_ip", "request_body", "response_body_raw", "bearer_token", "private_key"} {
		if strings.Contains(sql, forbidden) {
			t.Fatalf("gateway persistence contains forbidden sensitive field %q", forbidden)
		}
	}
}
