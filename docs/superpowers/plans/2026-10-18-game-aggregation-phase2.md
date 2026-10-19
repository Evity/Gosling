# Game aggregation Phase 2 implementation

Goal: extend the accepted Demo catalog with IGDB discovery/metadata/ratings and explicitly confirmed Steam AppID links for official review summaries, current players and news. Preserve separate mode stores, legacy routes and existing all-in-one modules. Add no dependencies or commits.

The shared checkout contains the complete uncommitted Phase 1 and unrelated workspace changes. Continue in this checkout, preserve those edits and use explicit file ownership for parallel implementation.

## Tasks

1. **Source contracts and shared projection** — completed: Live availability/read ports and safe source errors; multiple metrics/review counts; suggested IDs; news snapshots; player/news current-value projections and deep-copy/validation updates.
2. **Official source adapters** — completed: shared IGDB token/client, startup and lazy hourly validation, IGDB catalog adapter and official Steam public readers. Independent source review passed; real Steam public reads passed after the strict legacy-news URL normalization. No undocumented Steam Store metadata dependency.
3. **Application and lifecycle** — completed: mode-aware source resolution and durable Live worker implemented; integrated fixes from the actual HTTP fixture driver and independent review for queue/revision/cancel/shutdown behavior. Preserve synchronous Demo behavior.
4. **Wiring and interface** — completed: wire the same IGDB client into both surfaces; expose available providers, explicit Steam AppID linking, source errors, player/news values and Live polling/cancel behavior in Games.
5. **Verification and delivery** — completed: build/vet/lint both stacks; drive source adapters and real HTTP/browser surfaces with isolated data. Record actual public Steam reads, unavailable IGDB credentials and all remaining validation gaps. Update API/setup/architecture docs and a Phase 2 delivery report.

## Contracts and scope

- Demo remains built in and is never used as a fallback for Live.
- Live IGDB requires Twitch client credentials. Steam public read capabilities are separately identified; the local Steam candidate is an AppID reference, not a verified store title.
- Steam review integration uses the official replacement `IUserReviewsService/GetAppReviews/v1`; the deprecated `/appreviews` endpoint is not the core implementation.
- IGDB-derived external IDs are suggestions only. Confirming a Steam link is an explicit operation; matching names never silently create it.
- File state remains schema 1 with additive optional fields; existing Phase 1 files must remain readable. New observations carry their confirmed mapping stamp.
- ITAD and conditional OpenCritic/Metacritic providers remain later phases. No SteamDB scraping or external project/account modifications.
- No new automated test files are scheduled in this continuation. Verification uses build/static checks and actual service/browser/adapter drivers; report test coverage gaps explicitly.

## Integration notes

The manual HTTP fixture driver passed the source, import, queue, manual-edit conflict, cancellation and startup recovery scenarios before final integration. The remaining worker cleanup is a reversible extraction of unchanged method bodies into lifecycle, claim, run and result files. Source-result and job revisions are published to the local work copy only after a successful storage commit; the first persistence failure is retained for Close. The same manual driver passed after extraction under the Go race detector. Existing automated tests are left unchanged.

Final manual evidence: the HTTP fixture driver passed under the Go race detector; real Steam import/sync/render passed in Firefox on 1280/768/375 widths, including manual edit/restore and mode isolation. A separate SDK driver ran the complete 90-second internal job budget and observed partial with eight persisted capability outcomes including SOURCE_TIMEOUT. The drivers were removed after capturing evidence; the delivery report will retain screenshots and the observation summary.

Delivery complete: final Go build/vet/lint (0 issues) and frontend build/lint passed; actual server restart preserved mode-isolated data and a three-capability Steam job succeeded. Final browser cancellation initially found a missing JSON Content-Type, fixed the cancel request and then observed canceled through the actual button. The report, ADR, API, domain documentation, setup guide, README and retained QA artifacts are updated. Owned processes, temporary data, drivers and debug journal were removed; no further Phase 2 work remains.
