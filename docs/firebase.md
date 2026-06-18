# Firebase

Firebase is used for identity, realtime projections, and storage. It is not the core database for listings, payments, verification, billing, or tours.

## Firebase Auth

The frontend signs users in with Firebase Auth and sends the Firebase ID token to the API gateway. The gateway verifies the token with Firebase Admin SDK and forwards trusted identity context to internal services.

Custom claims can include roles, but `user-service` remains the source of truth for profile and role assignment.

## Firestore Collections

Firestore collections are projection data:

- `/notifications/{notificationId}`
- `/users/{userId}/notification_feed/{notificationId}`
- `/tourStatus/{tourJobId}`
- `/leadsRealtime/{leadId}`
- `/leadsRealtime/{leadId}/messages/{messageId}`
- `/adminAlerts/{alertId}`

Projection owners:

- `tour-service` writes `/tourStatus`.
- `lead-service` writes `/leadsRealtime`.
- `notification-service` writes notifications and per-user feeds.
- `admin-service` and `notification-service` write admin alerts.

## Storage Paths

Private:

- `/private/users/{userId}/documents/{documentId}/{filename}`
- `/private/properties/{propertyId}/raw-videos/{mediaId}/{filename}`
- `/private/properties/{propertyId}/verification/{documentId}/{filename}`

Public after publish:

- `/public/properties/{propertyId}/photos/{mediaId}/{filename}`
- `/public/tours/{tourId}/assets/{assetName}`
- `/public/tours/{tourId}/thumbs/{nodeId}.jpg`
- `/public/tours/{tourId}/manifest/tour_manifest.json`

## Rules

- Buyers cannot read private documents.
- Owners upload only to their own private listing paths.
- Raw videos stay private.
- Admin document review should use backend-signed access.
- Published listing photos and tour assets can be public/CDN accessible.
- If Firestore or Storage metadata conflicts with PostgreSQL, PostgreSQL wins.

