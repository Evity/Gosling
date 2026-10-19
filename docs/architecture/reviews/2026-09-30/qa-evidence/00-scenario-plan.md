# Manual QA plan

Scope: `/tmp/gosling-review-20261001-DMwGyk/qa` at snapshot HEAD
`a16e4fee52cf44cf6a974e605e68f47c8f98249b` and source hash
`c6b61938b897de4fc75e2d5f4581ac3af82553cbb35c80776e4e5933a1202cec`.

Surface and invocation are recorded for every executed scenario. HTTP evidence
uses `curl -i --noproxy '*'`; terminal evidence uses captured command output;
temporary Go probes run only in the QA copy. No product files are modified.

Planned scenarios:

- S01 build, S02 vet, S03 full tests, S04 coverage, S05 API health/root.
- S06 create, S07 duplicate create, S08 get existing, S09 get missing,
  S10 malformed create, S11 update, S12 malformed update, S13 price update,
  S14 negative price, S15 delete, S16 get deleted, S17 search/filter,
  S18 on-sale, S19 top-rated, S20 sync/noop, S21 malformed pagination.
- S22 search cap reproduction with 10,001 records and page 101/page_size 100,
  compared with baseline.
- S23 huge page integer-overflow probe, S24 repository shared-pointer concurrent
  read/write race probe, S25 frontend build if existing dependencies permit.

Adversarial classes are mapped to the relevant scenarios in `qa.md`. A class is
marked not applicable only when the endpoint or change cannot trigger it.
