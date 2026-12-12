# Mobile Client→Trainer Payments — Reference

> **Status**: Reference / research notes (2026-05-27). Not a build spec.
>
> **Purpose**: Capture the platform-policy, architecture, fee, and VAT mechanics for letting clients pay trainers from the iOS and Android apps. Use this as the starting point when the feature is actually scheduled.

## Scope

The existing payments flow is **trainer subscription only, web-only**. Trainers pay MyFitnessGoals via Stripe on web; mobile is deliberately payment-blind (see [`.steering/workflows/payments.md`](../.steering/workflows/payments.md)).

This document covers the **separate, future** flow: **clients paying their trainer a monthly fee for 1:1 coaching, initiated from the iOS/Android app, with the money landing in the trainer's bank account.**

The existing trainer-subscription flow stays mobile-blind. Nothing here changes that.

## Platform policy — why Apple and Google do not take a cut

### The rule

Apple App Store Guideline 3.1.3(e) ("Goods and Services Outside of the App") permits external payment processing for services consumed outside the app, **explicitly including personal training and coaching when the app is a marketplace connecting buyers and sellers**. Google Play has an equivalent exemption for "physical services and goods" and 1:1 personal services.

**Concretely: Apple and Google take 0% on a client paying a specific named trainer for personal coaching via Stripe.** Same regulatory category as Uber drivers, Cameo creators, ClassPass in-person classes, TaskRabbit workers, Trainerize, Future, Mindbody.

### The narrow path

The exemption applies only when the offering is unambiguously a **personal service from a specific real human**, not a "premium digital tier". To stay on the safe side of policy:

| Do | Don't |
|---|---|
| Tie every payment to a specific named trainer ("Pay Marko for coaching") | Use generic language ("Upgrade to Premium", "Unlock plans") |
| Require the trainer to do real personal work (custom plans, real chat, video calls) | Sell pre-made plans that auto-deliver without a coach |
| Position the app as a coaching marketplace in App Store metadata | Describe it as "premium workout content" |
| Reference Guideline 3.1.3(e) in reviewer notes when submitting | Mix the marketplace tier with non-coach-attached digital purchases |

### Apple Pay / Google Pay are not Apple IAP / Play Billing

A common point of confusion. These are two completely separate things that share the "Apple/Google" name:

| Thing | What it is | Who takes a cut |
|---|---|---|
| **Apple Pay / Google Pay** | Card wallets. Tokenize a credit card so the user doesn't type 16 digits. Route through Stripe like any other card. | Nobody extra. Stripe's normal processing fee only. Apple/Google get €0. |
| **Apple IAP / Google Play Billing** | Apple/Google's own checkout system for digital goods consumed inside the app. | Apple/Google take 15–30%. This is what we are not using. |

Stripe's native PaymentSheet on iOS/Android supports Apple Pay and Google Pay out of the box — these appear as wallet buttons above the manual card form. Using them does not trigger any Apple/Google cut.

## Recommended architecture

**Stripe Connect Express + Destination Charges + Subscriptions.**

- **Stripe Connect Express** — each trainer onboards their own Stripe Express account via a Stripe-hosted form (KYC, bank account, tax ID). Stripe owns the onboarding UI and most compliance. Trainer gets a read-only Stripe Express dashboard. Standard marketplace pattern (Uber Eats, Instacart, ClassPass).
- **Destination charges** — the PaymentIntent runs on the platform's Stripe account with `transfer_data.destination=<trainer_account>` and `application_fee_percent`. The client's bank statement shows "MyFitnessGoals", which keeps trust and dispute handling on the platform side. Stripe automatically nets the platform fee from the trainer's payout.
- **Subscriptions** — one Stripe Subscription per active training contract, billed monthly. Cancelled when the contract ends or is cancelled. Handles dunning, retries, and `invoice.payment_failed` webhooks automatically.

### Mobile checkout UX

**Native Stripe PaymentSheet** (iOS + Android SDKs). The flow:

1. Client receives a contract offer with a monthly price.
2. Taps "Accept & Pay" → mobile calls `POST /api/v1/training-contracts/{id}/payment-intent`.
3. Backend creates a SetupIntent on the trainer's Connect account (destination model), returns `client_secret` + ephemeral key.
4. Mobile presents `PaymentSheet` — shows Apple Pay / Google Pay wallet button at top, manual card form below.
5. On success, backend creates the actual Stripe Subscription and activates the training contract.

For renewal failures (mid-contract card declines), the same `PaymentSheet` is reused with a fresh SetupIntent to update the payment method.

### Connect account type — Standard vs Express vs Custom

- **Express (recommended)**: fastest, Stripe owns onboarding UI, trainer gets a slim dashboard. Best fit when trainers don't already have a Stripe account.
- **Standard**: trainer manages a full Stripe account, OAuth flow. Better if many trainers already have Stripe.
- **Custom**: full white-label, platform handles every UI surface, maximum compliance burden. Overkill here.

## Money flow on a €80/month example

Assumes EU client paying with an EEA card, Croatian platform (25% VAT registered, OSS-enabled), single currency (EUR), prices shown to clients are **VAT-inclusive**.

### Stripe fees in the EU

| Card origin | Stripe processing fee |
|---|---|
| EEA card (Croatian, German, French, Italian…) | 1.5% + €0.25 |
| UK card | 2.5% + €0.25 |
| Non-EEA card (US, Asia, etc.) | 2.9% + €0.25 + 2% currency conversion if not EUR |
| Stripe Connect Express surcharge | +0.4% (varies — verify with Stripe directly) |

For a €80 charge on an EEA card:
- Stripe processing: 1.5% × €80 = €1.20
- Fixed: €0.25
- Connect Express surcharge: 0.4% × €80 = €0.32
- **Total Stripe: ~€1.77**

### Who pays the Stripe fee — standard pattern

The default marketplace pattern is **trainer eats the Stripe processing fee**. Same model Trainerize, Future, Cameo, Fiverr use. Predictable for the platform, expected by trainers.

The alternative (platform eats Stripe fees) exists but exposes the platform to fee volatility on non-EU cards.

### Combined flow on €80 (VAT-inclusive, Croatian client, 25% VAT)

```
Client charged:              €80.00  (VAT-inclusive price)

VAT (Croatia 25%):           €16.00  → remitted via OSS (€80 × 25/125)
Net price:                   €64.00

Stripe processing fee:        €1.77  → Stripe
Platform fee:                  ???   → platform (configurable application_fee_percent on subscription)

Trainer payout:              remainder, lands in trainer's bank in 2–7 days
```

### Same flow for a German client (19% VAT)

```
Client charged:              €80.00
VAT (Germany 19%):           €12.77  → remitted to Germany via OSS
Net price:                   €67.23

Stripe processing fee:        €1.77
Platform fee:                  ???

Trainer payout:              remainder
```

## VAT mechanics

Croatia is in the EU, so the platform must follow EU VAT rules for B2C cross-border digital and personal services.

### Place of supply

| Delivery method | VAT treatment |
|---|---|
| Live video calls, real-time chat, in-person sessions | "Live services" — place of supply = customer's country |
| Pre-recorded videos, downloadable PDFs, auto-generated plans | "Electronically supplied services" (ESS) — always customer's country |

MyFitnessGoals delivers a mix (live chat + structured/digital plans). The conservative reading is to treat the whole thing as **ESS** and charge VAT at the client's country rate. Confirm with an EU VAT-experienced accountant before going live.

### Merchant of record

- **Destination charges** (recommended) → the **platform** is generally the merchant of record. The platform collects and remits VAT.
- **Direct charges** → the **trainer** is the merchant of record. Each trainer would handle their own VAT. Impractical at any meaningful trainer count.

### EU cross-border threshold

- **Under €10,000/year cross-border B2C revenue**: charge home-country VAT (Croatian 25%) on all EU sales. File in Croatia only.
- **Over €10,000/year cross-border**: must charge customer's country rate. File via **OSS (One-Stop Shop)** quarterly through the Croatian tax authority.

OSS handles all EU member-state VAT in one quarterly filing. The Croatian VAT registration (already in place for the existing business) covers this — just add OSS to it.

### Stripe Tax

Stripe sells a managed tax product:
- Calculates VAT per country automatically based on customer location.
- Adds VAT to the charge correctly.
- Generates VAT-compliant invoices.
- Produces an OSS-ready quarterly report.
- Fee: **0.5% per transaction** (~€0.40 on €80).

For an EU-spanning B2C marketplace, Stripe Tax is essentially required — calculating and remitting per-country VAT manually is paperwork-heavy and error-prone.

## Industry reference — other platform cuts

External research, for sizing intuition only:

| Platform | Platform cut |
|---|---|
| Trainerize | 0% (pure trainer SaaS, like MyFitnessGoals' existing model) |
| TrueCoach | 0% (pure SaaS) |
| Cameo | 25% |
| Fiverr | 20% + buyer service fee |
| Substack | 10% |
| Patreon | 5–12% |
| Etsy | 6.5% + listing fees |
| Future | ~50% (white-label, very high-touch) |

For fitness coaching marketplaces the typical range is in the single-digit-to-low-double-digit percentages. Above ~15% trainers tend to steer clients to bank transfer to avoid the cut, which the platform cannot prevent.

## Implementation surfaces — at-a-glance

When this is scheduled, the work spans:

**Backend (Go)**
- `internal/infrastructure/stripe/connect_gateway.go` — Express account create, AccountLink generation, status queries.
- Extend subscription gateway for destination-charge subscriptions with `application_fee_percent` + `transfer_data.destination`.
- Separate webhook endpoint for Connect events: `account.updated`, `payout.failed`, `charge.dispute.created`, `invoice.payment_failed` on connected accounts.
- New entities: `TrainerStripeAccount`, `ClientTrainerSubscription`. Extend `Payment` with `trainer_id`, `client_id`, `application_fee_amount`, `transfer_destination`, `charge_type`.
- Hook into `TrainingContractService`: contract `accepted` → subscription created; `cancelled`/`completed` → subscription cancelled.
- Per AGENTS.md: 80%+ service-layer test coverage, sync notifications on every status change, sync indexes on every new synced table.
- Steering carveout: [`.steering/workflows/payments.md`](../.steering/workflows/payments.md) must be amended to allow client→trainer payment data on mobile under tightly scoped DTOs, while keeping trainer-subscription data mobile-blind.

**Web**
- Trainer onboarding wizard (Stripe AccountLink flow).
- Trainer "Earnings" dashboard, link to Stripe Express dashboard, refund button.
- Price + currency field on contract creation, with breakdown preview.
- Block contract sending until `charges_enabled` on the trainer's Connect account.

**Mobile (Kotlin Multiplatform)**
- Add `stripe-android` and `stripe-ios` SDKs; bridge through `expect`/`actual` in `shared/`.
- "Accept & Pay" screen on incoming priced contracts. Present PaymentSheet (Apple Pay / Google Pay / card).
- Renewal-failed state with CTA to update payment method (reuse PaymentSheet with SetupIntent).
- Mobile sync DTOs must still not contain Stripe IDs, amounts, currencies, or Stripe URLs — only contract payment states (`paid`, `payment_failed`, `awaiting_payment`).

**Ops, legal, compliance**
- Submit the Stripe Connect **platform application** before any code — Stripe's review can take 1–2 weeks.
- Update ToS and privacy policy for both trainers (Connect agreement) and clients (refund and dispute policy).
- Refund / dispute policy: who can refund, time window, who absorbs Stripe's dispute fee (~€15).
- Enable Stripe Tax (0.5% fee) and add OSS registration to the existing Croatian VAT setup.
- App Store / Play Store submission notes citing Guideline 3.1.3(e), positioning as a 1:1 coaching marketplace.

## Open decisions for when this is scheduled

These are deferred until the feature is actually picked up. Listed here so they aren't forgotten:

1. **Connect Express vs Standard.** Express is the default recommendation. Standard if a significant share of trainers already have a Stripe account they want to use.
2. **Single currency (EUR) for v1, or multi-currency.** Multi-currency adds 1% currency-conversion fees plus FX-rate display complexity. Single-currency strongly recommended for v1.
3. **Existing contracts have no price.** Two options: grandfather them as price-free (legacy contracts continue without payment), or require trainers to set a price before the next renewal. Probably grandfather + opt-in.
4. **Refund self-service.** Whether trainers can refund directly from the Earnings dashboard, or whether refunds are platform-only via admin. Trainer self-service is more scalable but introduces edge cases (partial-month refunds with platform-fee handling).
5. **Pause vs cancel on payment failure.** When a monthly renewal fails after retries, does the training contract pause (preserve state, no client access) or cancel (require re-accept)? Stripe's smart retries cover the first 3 weeks; after that a decision is needed.
6. **What VAT category to declare.** "Live coaching service" vs "Electronically supplied service". The ESS interpretation is conservative; the live-service interpretation is more favourable in some jurisdictions. Accountant confirmation required.

## Related

- [`.steering/workflows/payments.md`](../.steering/workflows/payments.md) — current mobile-blind policy (trainer subscriptions). This document describes a future, narrowly scoped exception for client→trainer payments only.
- [`.steering/workflows/sync-notifications.md`](../.steering/workflows/sync-notifications.md) — sync rules that any new payment-state mutations must follow.
- Stripe Connect docs: <https://stripe.com/docs/connect>
- Apple Guideline 3.1.3(e): <https://developer.apple.com/app-store/review/guidelines/#payments>
