# Gosling manual QA report

Scope: QA copy `/tmp/gosling-review-20261001-DMwGyk/qa`, snapshot HEAD
`a16e4fee52cf44cf6a974e605e68f47c8f98249b`, source snapshot SHA-256
`c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec`.
Evidence directory: `/home/evity/Repos/Gosling/docs/architecture/reviews/2026-09-30/qa-evidence`.
Overall verdict: **FAIL**. The executed QA found reproducible search pagination,
oversized-page, and shared-pointer concurrency defects.
The product source and main worktree were not modified. HTTP scenarios ran against
the QA binary at `http://127.0.0.1:19081` with `curl -i --noproxy '*'`; the root
agent was informed of this endpoint and PID, but no successful root-agent curl
against port 19081 is claimed here.
Diff SHA-256: `05b3222a1de9c9265571134780f35b9b8f3a9ec45f111adea402f081c11cf665`.

## Result summary

- Build, vet, full tests, repeated tests, and targeted API CRUD/error/filter flows passed.
- Search pagination over 10,001 records fails at page 101: 0 returned instead of 1.
- The live huge-page request returns HTTP 500 after a recovered slice-bounds panic.
- Shared aggregate pointers produce a race detector failure under concurrent read/write.
- The existing 1,000-record sale query cap is present in both QA and baseline repository implementations; baseline `GetOnSaleGames` separately reports the empty page length as total 0.
- Lint is blocked by the installed Go toolchain mismatch; frontend build is unavailable because `tsc` is not installed.

## manualQa

### surfaceEvidence

| scenario id | criterion reference | surface | exact invocation | verdict | artifactRefs |
|---|---|---|---|---|---|
| S01 | C1 | QA copy Go build | `go build ./...` | PASS | A02 |
| S02 | C2 | QA copy Go vet | `go vet ./...` | PASS | A03 |
| S03 | C3 | QA copy Go tests | `go test ./...` | PASS | A04 |
| S04 | C3 | QA copy repeated tests | `go test -count=3 ./...` | PASS | A53 |
| S05 | C4 | QA copy package coverage | `go test -cover ./...` | PASS | A05 |
| S06 | C5 | HTTP health | `curl -i --noproxy '*' -sS http://127.0.0.1:19081/health` | PASS | A24 |
| S07 | C5 | HTTP root fallback | `curl -i --noproxy '*' -sS http://127.0.0.1:19081/` | PASS | A25 |
| S08 | C5 | HTTP API index | `curl -i --noproxy '*' -sS http://127.0.0.1:19081/api/v1/` | PASS | A26 |
| S09 | C6 | HTTP create game | `curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{"id":"qa-1","name":"QA Alpha","genres":["Action","RPG"]}' http://127.0.0.1:19081/api/v1/games` | PASS | A28 |
| S10 | C7 | HTTP duplicate create | `curl -i --noproxy '*' -sS -X POST -H 'Content-Type: application/json' --data '{"id":"qa-1","name":"QA Alpha duplicate"}' http://127.0.0.1:19081/api/v1/games` | PASS | A29 |
| S11 | C6 | HTTP get existing | `curl -i --noproxy '*' -sS http://127.0.0.1:19081/api/v1/games/qa-1` | PASS | A30 |
| S12 | C7 | HTTP malformed create and invalid JSON | POST missing required name; POST body `{bad-json` | PASS | A31, A32 |
| S13 | C6 | HTTP update game | `curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{"description":"updated","developer":"QA Dev"}' http://127.0.0.1:19081/api/v1/games/qa-1` | PASS | A33 |
| S14 | C7 | HTTP malformed update | `curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{bad-json' http://127.0.0.1:19081/api/v1/games/qa-1` | PASS | A34 |
| S15 | C8 | HTTP price history | `curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{"price":59.99,"currency":"USD"}' http://127.0.0.1:19081/api/v1/games/qa-1/price`, then `curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{"price":29.99,"currency":"USD"}' http://127.0.0.1:19081/api/v1/games/qa-1/price` | PASS | A35, A36 |
| S16 | C7 | HTTP negative price | `curl -i --noproxy '*' -sS -X PUT -H 'Content-Type: application/json' --data '{"price":-1,"currency":"USD"}' http://127.0.0.1:19081/api/v1/games/qa-1/price` | PASS | A37 |
| S17 | C8 | HTTP structured search filters | `curl -i --noproxy '*' -sS 'http://127.0.0.1:19081/api/v1/games?query=QA&genres=Action&min_price=20&max_price=40&on_sale=true&page=1&page_size=20'` | PASS | A38 |
| S18 | C8 | HTTP on-sale query | `curl -i --noproxy '*' -sS 'http://127.0.0.1:19081/api/v1/games/on-sale?page=1&page_size=20'` | PASS | A39 |
| S19 | C8 | HTTP top-rated query | `curl -i --noproxy '*' -sS 'http://127.0.0.1:19081/api/v1/games/top-rated?limit=10'` | PASS | A40 |
| S20 | C6 | HTTP Steam sync/noop client | `curl -i --noproxy '*' -sS -X POST http://127.0.0.1:19081/api/v1/games/qa-1/sync` | PASS | A41 |
| S21 | C7 | HTTP malformed pagination | `curl -i --noproxy '*' -sS 'http://127.0.0.1:19081/api/v1/games?page=abc&page_size=-1'` | PASS | A42 |
| S22 | C6 | HTTP delete and stale read | `curl -i --noproxy '*' -sS -X DELETE http://127.0.0.1:19081/api/v1/games/qa-1`, then `curl -i --noproxy '*' -sS http://127.0.0.1:19081/api/v1/games/qa-1`, then `curl -i --noproxy '*' -sS -X DELETE http://127.0.0.1:19081/api/v1/games/qa-1` | PASS | A43, A44, A45 |
| S23 | C9 | QA service harness, 10,001 records | `go test ./internal/application/service -run TestManualQASearchCap -v` | FAIL (probe PASS; behavior FAIL): page 101 returned 0; expected 1 | A46, A47, A57, A59 |
| S24 | C9 | QA service harness, 1,001 sale records | `go test ./internal/application/service -run TestManualQASaleCap -v` | FAIL (probe PASS; behavior FAIL): QA total 1,000 and page 11 returned 0; baseline application total is 0 | A51, A52, A57, A59 |
| S25 | C10 | HTTP oversized integer page | `curl -i --noproxy '*' --max-time 5 -sS 'http://127.0.0.1:19081/api/v1/games?page=9223372036854775807&page_size=100'` | FAIL: HTTP 500; recovery log shows slice-bounds panic | A48 |
| S26 | C11 | QA race harness | `go test -race ./internal/application/service -run TestManualQASharedPointerRace -count=1 -v` | FAIL: race detector reports aggregate write/read race | A49, A58, A60 |
| S27 | C12 | QA frontend build | `npm run build` in `web/frontend` | INCONCLUSIVE: `tsc` unavailable; browser run not possible without build/dependencies | A50 |

### adversarialCases

| scenario id | criterion reference | adversarial class | expected behavior | verdict | artifactRefs |
|---|---|---|---|---|---|
| A01 | C7 | malformed JSON and missing required field | HTTP 400 with structured invalid-request response | PASS | A31, A32 |
| A02 | C7 | duplicate and stale retry | duplicate create is 409; delete of missing object is 404 | PASS | A29, A45 |
| A03 | C7 | invalid boundary value | negative price is rejected with HTTP 400 | PASS | A37 |
| A04 | C9 | pagination boundary above 10,000 | page 101 of 10,001 records returns the final record | FAIL (probe PASS; behavior FAIL) | A46, A47, A57, A59 |
| A05 | C9 | inherited query cap | sale query behavior is compared with baseline at 1,001 records | FAIL (probe PASS; behavior FAIL): QA total 1,000; baseline application total 0 from its page-slice implementation | A51, A52, A57, A59 |
| A06 | C10 | integer overflow / oversized page | request is rejected or returns an empty page without panic | FAIL: HTTP 500 and recovered slice-bounds panic | A48, A22 |
| A07 | C11 | concurrent shared-pointer access | repository boundary must not expose an unsynchronized mutable aggregate | FAIL: `-race` reports concurrent write/read | A49 |
| A08 | C12 | misleading success output | non-zero lint failure must remain visible in captured output | PASS: `make lint` exits 2 with Go typecheck errors | A06 |
| A09 | C3 | repeated test run / flake check | three consecutive full test runs remain green | PASS | A53 |
| A10 | C12 | frontend dependency gap | build/browser result must be recorded rather than inferred | INCONCLUSIVE: `tsc` command missing | A50 |
| A11 | C5 | prompt injection | N/A: Gosling exposes no prompt or LLM input surface |
| A12 | C5 | cancel/resume or stale workflow state | N/A: this service has no cancel/resume workflow endpoint |
| A13 | C5 | external network timeout and full Docker stack | N/A: review scope excludes full Docker stack and external backend writes |

### artifactRefs

| id | kind | description | path |
|---|---|---|---|
| A02 | log | `go build ./...`, exit 0 | `qa-evidence/02-go-build.log` |
| A03 | log | `go vet ./...`, exit 0 | `qa-evidence/03-go-vet.log` |
| A04 | log | full Go test suite, exit 0 | `qa-evidence/04-go-test.log` |
| A05 | log | package coverage output | `qa-evidence/05-go-test-coverage.log` |
| A06 | log | lint failure and exit 2 | `qa-evidence/06-make-lint.log` |
| A22 | transcript | live tmux server transcript including recovered panic | `qa-evidence/22-server-tmux.log` |
| A24 | HTTP log | health response 200 | `qa-evidence/24-s05-health.log` |
| A25 | HTTP log | root response 200 | `qa-evidence/25-s05-root.log` |
| A26 | HTTP log | API index response 200 | `qa-evidence/26-s05-api-info.log` |
| A28 | HTTP log | create response 201 | `qa-evidence/28-s06-create.log` |
| A29 | HTTP log | duplicate response 409 | `qa-evidence/29-s07-duplicate-create.log` |
| A30 | HTTP log | get response 200 | `qa-evidence/30-s08-get-existing.log` |
| A31 | HTTP log | missing name response 400 | `qa-evidence/31-s10-malformed-create.log` |
| A32 | HTTP log | invalid JSON response 400 | `qa-evidence/32-s10-invalid-json.log` |
| A33 | HTTP log | update response 200 | `qa-evidence/33-s11-update.log` |
| A34 | HTTP log | malformed update response 400 | `qa-evidence/34-s12-malformed-update.log` |
| A35 | HTTP log | initial price response 200 | `qa-evidence/35-s13-price-initial.log` |
| A36 | HTTP log | sale price response 200 and `is_on_sale:true` | `qa-evidence/36-s13-price-sale.log` |
| A37 | HTTP log | negative price response 400 | `qa-evidence/37-s14-negative-price.log` |
| A38 | HTTP log | combined search filters response 200 | `qa-evidence/38-s17-filter-search.log` |
| A39 | HTTP log | on-sale response 200 | `qa-evidence/39-s18-on-sale.log` |
| A40 | HTTP log | top-rated response 200 | `qa-evidence/40-s19-top-rated.log` |
| A41 | HTTP log | sync response 200 | `qa-evidence/41-s20-sync-noop.log` |
| A42 | HTTP log | malformed pagination response 400 | `qa-evidence/42-s21-malformed-pagination.log` |
| A43 | HTTP log | delete response 204 | `qa-evidence/43-s15-delete.log` |
| A44 | HTTP log | deleted read response 404 | `qa-evidence/44-s16-get-deleted.log` |
| A45 | HTTP log | repeated delete response 404 | `qa-evidence/45-s09-delete-missing.log` |
| A46 | harness log | QA search cap: total 10,001, returned 0 | `qa-evidence/46-s22-qa-cap.log` |
| A47 | harness log | baseline search cap: total 10,001, returned 1 | `qa-evidence/47-s22-baseline-cap.log` |
| A48 | HTTP log | huge page HTTP 500 | `qa-evidence/48-s23-huge-page.log` |
| A49 | race log | `go test -race` data race report | `qa-evidence/49-s24-shared-pointer-race.log` |
| A50 | build log | frontend build unavailable: `tsc` missing | `qa-evidence/50-s25-frontend-build.log` |
| A51 | harness log | QA sale cap: total 1,000, returned 0 | `qa-evidence/51-s26-qa-sale-cap.log` |
| A52 | harness log | baseline sale query: page 11 returns total 0 from the application implementation | `qa-evidence/52-s26-baseline-sale-cap.log` |
| A53 | log | three repeated full test runs | `qa-evidence/53-go-test-repeat.log` |
| A54 | scope log | HEAD, worktree status, diff hash | `qa-evidence/54-scope-state.log` |
| A55 | cleanup log | tmux, binary, temporary probes, and baseline harness copy removed | `qa-evidence/55-cleanup.log` |
| A56 | check log | final report and evidence non-empty; temporary probes absent | `qa-evidence/56-final-artifact-check.log` |
| A57 | source | reconstructed cap probe used for fresh rerun; original temporary source was deleted before this revision | `qa-evidence/57-reconstructed-cap-probe.go.txt` |
| A58 | source | reconstructed race probe used for fresh rerun; original temporary source was deleted before this revision | `qa-evidence/58-reconstructed-race-probe.go.txt` |
| A59 | rerun log | reconstructed cap probe: QA search and sale results | `qa-evidence/59-s22-reconstructed-cap-rerun.log` |
| A60 | rerun log | reconstructed race probe: race detector failure | `qa-evidence/60-s24-reconstructed-race-rerun.log` |
| A61 | source log | baseline application page-slice behavior and shared repository 1,000 limit | `qa-evidence/61-baseline-sale-source.log` |
| A62 | cleanup log | reconstructed QA probes removed after rerun | `qa-evidence/62-revision-cleanup.log` |
| A63 | check log | revised report, probe sources, rerun logs present; temporary probes absent | `qa-evidence/63-revision-final-check.log` |

## Findings grounded in executed evidence

1. Search cap: `internal/application/service/game_service.go:109` asks the
   repository for only `maxFetchLimit` (10,000) records before slicing at
   `pageBounds` (`:172`). With 10,001 records, page 101 therefore has total
   10,001 but no slice item. The immutable baseline returns the final item in
   the same harness (`A46` versus `A47`).
2. Huge page: `internal/application/service/game_service.go:106` computes
   `(page-1)*pageSize` without overflow protection. The HTTP request produced
   HTTP 500 and the server transcript identifies `slice bounds out of range` at
   `game_service.go:120` (`A48`, `A22`).
3. Shared pointer race: `internal/infrastructure/persistence/memory/game_repository.go:25`
   stores `*GameAgg` and `:38` returns that pointer. The race harness mutates
   the aggregate while reading it and `go test -race` reports writes from
   `GameAgg.UpdatePrice` against reads from `PriceHistories` (`A49`).
4. Sale cap inheritance: `internal/infrastructure/persistence/memory/game_repository.go:235`
   calls `repo.Search(..., 1000, 0)` in both QA and baseline. The QA service’s
   10,000 fetch limit does not remove this lower repository cap. The QA copy
   reports total 1,000 and page 11 returns zero. Baseline `GetOnSaleGames` is a
   separate application behavior at `baseline/internal/application/service/game_service.go:263`:
   it passes page-size and offset to `FindOnSale`, then reports the returned
   slice length as total. Baseline total 0 therefore does not independently prove
   the cap; the cap is confirmed by the shared QA and baseline `FindOnSale`
   source (`A51`, `A52`).

## Cleanup and gaps

The live server ran in tmux session `goslingqa` at PID 16077 and was exposed to
the root agent; this report does not claim a successful root-agent curl against
19081. The session was stopped. The QA binary, temporary probe tests
(`manual_qa_cap_test.go` and `manual_qa_pointer_race_test.go`), and temporary
baseline harness copy were removed. The original temporary probe source files
were deleted before this revision; A57 and A58 are clearly labeled reconstructed
sources used for fresh reruns, not byte-for-byte claims about the originals. The
reconstructed QA copies were then removed after the reruns, with their source
preserved in `qa-evidence`.
Logs, the API harness source, scenario plan, and this report remain under
`qa-evidence`.

Lint could not run to completion because the installed linter’s Go type checker
does not understand the installed standard library (`math/rand/v2` generic
errors). Frontend browser verification is unavailable because the existing
frontend dependencies are not installed (`tsc: command not found`); no package
installation was attempted. Full Docker and external backend scenarios were
outside the review scope.

## Delivery normalization

The root agent renamed the preserved Go probes to `.go.txt` after execution.
Their bytes are unchanged; this prevents review evidence from becoming an extra
Go package during `go build ./...`. The historical rerun and cleanup logs were
not rewritten. See `qa-evidence/README.md` for replay instructions.
