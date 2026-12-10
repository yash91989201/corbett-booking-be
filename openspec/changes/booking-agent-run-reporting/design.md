# Design

## Context

The internal run service owns lifecycle changes and append-only logs. Booking detail and log routes are readable by assigned agents. Feedback already has its own agent write route.

## Goals / Non-Goals

**Goals** — Allow Android to report readiness and a run outcome for its active assignment with duplicate prevention and durable result visibility.

**Non-Goals** — General agent write access to booking configuration, payment credentials, and changes to the feedback contract.

## Decisions

- Add dedicated readiness, start, and report operations under the booking ID. Define them in OpenAPI with typed payloads, cookie session and CSRF rules, and conflict responses. Route them through the run service. The server selects the allowed status transition from the operation and validated outcome.
- Bind one live ready attempt to the booking revision and assigned agent. Use a bounded readiness lifetime and release readiness when the screen closes. Expire abandoned readiness and return unstarted bookings to `CREATED`. While `READY`, use the existing edit conflict rule for non-`CREATED` bookings. Revalidate assignment, revision and attempt within the write transaction.
- Gate the start claim on server time and a valid prepared attempt. Use the same claim for response retries. Keep the internal transition path covered for existing producers. Record the change to `BOOKING` through the dedicated run lifecycle before accepting a permit outcome.
- Validate report fields and permitted result URLs. Store the status, result and the submitted bounded log batch in one transaction. Check replay identity and payload before appending. Retain the existing separate log read API. Real completion and dry-run completion use distinct accepted outcomes and test guards.
- Update web status labels, filters where present, individual and bulk action eligibility, conflict recovery and result/log views from the new contract. The current detail, logs and feedback endpoints remain the web read and feedback entry points.

## Risks / Trade-offs

- A stale screen or concurrent devices could act on the same booking. Backend locks and an attempt-scoped start claim give one device authority to dispatch.
- A report can fail after commit from the client's perspective. Stable report identity lets a repeated submission return its original accepted outcome.

## Migration Plan

Apply the `READY` schema and transition support together with OpenAPI and the web status changes. Release the Android client after the API is deployed. Check existing internal producers and stored run records before rollout.
