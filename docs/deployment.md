# Deployment

## MVP Production

- Deploy Go services to Cloud Run.
- Deploy frontend to Firebase Hosting or Vercel.
- Use Cloud SQL PostgreSQL with one database per service.
- Use Pub/Sub for event transport.
- Use Firebase Auth for login.
- Use Firebase Storage/GCS for uploads and tour assets.
- Use Firestore for realtime projections.
- Use Secret Manager for provider keys and database URLs.
- Use Cloud Logging/Monitoring.

## Scaling Path

- Split high-traffic databases into separate Cloud SQL instances.
- Replace PostgreSQL full-text search with Meilisearch, Typesense or Elasticsearch when needed.
- Move analytics event streams to BigQuery or a warehouse when reporting outgrows PostgreSQL.
- Add Cloud Tasks for retry-heavy jobs if Pub/Sub consumers need delayed scheduling.

## Required Runtime Signals

- Structured JSON logs.
- Request ID correlation.
- Trace ID propagation.
- Tour job ID in all pipeline logs.
- Metrics for video uploads, quality failures, reconstruction success, average reconstruction time, AI cost, payment conversion, lead conversion, tour views and failed jobs.

