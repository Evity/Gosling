# Game aggregation implementation plan

**Goal:** deliver the approved Phase 1 Demo loop: a durable game catalog with source mapping, discovery/import, catalog details and visible sync jobs, while preserving the legacy `/api/v1/games` contract and the existing learning workspace.

**Constraints:** keep Demo and Live data in separate stores; do not infer source IDs from legacy game IDs; keep scores/offer provenance source-specific; retain the existing in-memory path for unit tests; add no dependencies; do not alter unrelated all-in-one work already in the shared checkout.

## Steps

1. **Domain contract** — completed: catalog game/link/snapshot/job types, atomic catalog-store contract, and tests for mapping uniqueness, revision filtering, null-vs-zero ratings and deep-copy isolation.
2. **Durable game store** — completed: mode-specific JSON persistence, fixed process writer locks, atomic commits, full legacy `repo.GameStore`, reopen/collision/corruption/failed-commit coverage.
3. **Demo application/API** — completed: source discovery, confirmed imports, catalog queries, field edits, source-link revision and durable Demo sync jobs; new routes/error codes; legacy Demo/noop headers. Application and router integration tests pass.
4. **Games surface** — completed: add internal Library / Discover / Jobs navigation, source confirmation before import, details/provenance and sync status using existing DESIGN tokens and primitives; document the catalog API and storage decision.
5. **Verification** — completed: Go suite and core race checks passed; final Go build/vet/lint and frontend build/lint passed. Real HTTP and restart checks passed. Firefox completed discovery/import/edit/reset/remapping/repeated sync/region filtering/Live isolation/error retry; Library/Discover/Jobs/Detail fit 1280/768/375 widths with no page or console errors. A final metadata genres/platforms fix was verified through build/vet/lint, browser and HTTP; automated tests were not rerun after that last fix. Results and provider boundaries are recorded in `docs/architecture/delivery/game-aggregation-phase1/REPORT.md`.

## Execution notes

- Work proceeds in the existing shared checkout because it contains extensive unrelated, uncommitted learning-workspace changes that cannot be reconstructed safely in a new worktree. Only files listed in the implementation diff are in scope.
- This plan starts with Demo as a complete no-credential workflow. Real IGDB/Steam/ITAD adapters and conditional OpenCritic/Metacritic providers remain follow-up phases from the approved design; provider credentials and verified endpoint permissions are not available in the current task context.
- No commits are created during this implementation.
- Verification found and fixed current-value duplication, idempotent import replay semantics, false no-data timestamps, partial sync reporting, manual metadata preservation, stale genres/platforms after remapping, retry behavior, mode-switch stale detail and mobile Jobs overflow. Independent read-only reviews checked the backend fixes and API documentation. Real providers remain the separately scoped Phases 2–4.
