# Proposal

## Why

Super admins and admins need first-class edit pages for the accounts they already manage. The existing staff tables already provide account creation, row actions, and bulk deletion.

## What Changes

- Add dedicated admin-account edit pages under `/platform` and agent-account edit pages under `/console`.
- Reuse the current tables, forms, role guards, and credential actions for the permitted account manager.

## Capabilities

### New Capabilities

### Modified Capabilities

- `booking-accounts` — Require dedicated edit pages from the existing role-scoped staff account tables.

## Dependencies

Depends on the existing `booking-accounts` capability and can be implemented independently of the booking changes.

## Impact

Update the existing SvelteKit staff account surfaces. The current account APIs, account permissions, and Android app stay outside this change.
