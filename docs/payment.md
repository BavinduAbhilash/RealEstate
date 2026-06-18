# Payment Architecture

The MVP charges only for platform services:

- Verified listing.
- AI walkable tour.
- Featured/promoted listing.
- Subscription.
- Prepaid tour credits.
- Manual invoice.

The platform does not process full property purchase payments.

## Service Split

`billing-service` owns pricing, plans, subscriptions, credit packages and invoices.

`payment-service` owns checkout sessions, provider webhooks, idempotent payment state, transactions, refunds and seller credits.

## Providers

Implemented skeletons:

- Mock provider for local development.
- PayHere placeholder.
- WEBXPAY placeholder.

Rules:

- Never store card data.
- Never trust frontend payment success.
- Mark success only after verified provider webhook or trusted provider status check.
- Webhooks must be idempotent.
- Admin refunds must be audit logged by `admin-service`.
- Use LKR as the primary currency.

