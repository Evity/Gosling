# Design

Gosling Learning Workbench 的既有设计系统与游戏聚合增强草案。

## 0. Research Log

- Embedded references: operational console direction selected from the frontend design router and designpowers review guidance; no external brand was copied.
- Existing surface: the original Vite game CRUD UI was inspected and its behavior is preserved behind the Games tab.
- Lazyweb and image drafts: skipped because this is an internal product console with an explicit visual brief and no image requirement.

## 1. Direction

Gosling is a developer control room: deep ink navigation anchors a warm white workspace, with emerald used for active state and safe actions. The signature surface is the slim activity rail and compact data cards that make demo versus live provenance visible at a glance.

## 2. Tokens

- Color: ink `#10231f`, ink-soft `#18332d`, canvas `#f6f7f4`, panel `#ffffff`, warm `#eceee8`, line `#d9ded7`, text `#1a2824`, muted `#66726c`, emerald `#0c8f67`, emerald-dark `#066348`, amber `#b7791f`, danger `#c04747`.
- Typography: UI uses system sans (`Inter`, `ui-sans-serif`, sans-serif); metadata and provider IDs use `ui-monospace`, monospace.
- Spacing: 4px base, with 8/12/16/24/32px steps. Main panel uses 32px desktop and 20px compact padding.
- Shape: 10px panel radius, 7px controls, 4px tags. Borders are 1px and shadows are low contrast only.

## 3. Layout

- App shell is a two-column grid: 244px fixed sidebar plus a scrollable main canvas at desktop; sidebar becomes a horizontal compact rail on <= 768px.
- Content grid uses `minmax(min(100%, 320px), 1fr)` to avoid horizontal overflow. Main scroll ownership is the document, with no nested fixed-height content panels.
- Desktop target is 1280px, tablet 768px, mobile 375px. At mobile, cards stack, action toolbars wrap, and tables become compact list rows.

## 4. Component anatomy

- `WorkbenchShell`: sidebar, environment status, workspace header, and route switching.
- `MetricCard`: label, value, provenance note, optional trend marker.
- `SurfaceCard`: title row, description, content, footer actions.
- `ModeBadge`: explicit demo/live status; configured is never presented as connected.
- `ActionForm`: provider action fields, mode selector, submit state and typed error state.
- `DataTable`: responsive rows with empty and loading states.
- `Dialog`: keyboard closable form surface with focus-visible controls.

## 5. States and interaction

- Every async module has loading, empty, error, and resolved states. Errors include retry where the operation is safe.
- Buttons use inline SVG icons with accessible labels; no emoji icons.
- Hover changes border/foreground only. Focus uses a 2px emerald ring. Motion is limited to 160ms opacity/transform on real interaction.
- Demo actions are visibly labeled and never imply a live side effect. Live is disabled when meta reports `allow_live: false`.
- Secret provider values are never rendered; only required environment variable names are shown.

## 6. Accessibility and adaptive rules

- All controls have visible labels or accessible names, keyboard focus, and disabled states.
- Color is paired with text labels for mode, status, and errors. Respect `prefers-reduced-motion`.
- Minimum pointer target is 40px. CJK and long provider names wrap naturally.

## 7. Accepted debt

- No remote visual regression harness is added in this change; root agent owns real browser QA.
- Remote provider credentials cannot be exercised locally; demo and missing-configuration states are the source of truth.

## 8. Handoff

Keep API boundary parsing strict and local. UI files stay below 250 lines where practical; shared tokens remain in CSS, and data fetching stays in `src/api`.

## Source of truth

- Status: **Draft** for the game aggregation enhancement, dated 2026-10-18. Existing sections 0–8 describe the current workbench direction; the new screens below are proposed and have not been built.
- Product surfaces: existing ten workbench tabs plus nested Games library, discovery/import, game detail and sync jobs.
- Detailed product/technical draft: [game aggregation design](docs/superpowers/specs/2026-10-18-game-aggregation-design.md).
- Evidence reviewed: `web/frontend/src/{navigation.ts,App.tsx,App.css}`, `pages/GamesPage.tsx`, `components/{GameCard,GameForm,ui}.tsx`, game API/types, current app wiring, source registry, GameStore and MySQL adapter; existing 375/768/1280 screenshots are historical evidence paths and are not new visual approval.
- Frontend design router and designpowers direction/review references were read for design governance. This is the existing-system branch; tokens and component grammar are preserved. No image concepts or new runtime UI were produced.

## Brand

Developer control room, quiet and explicit. Retain deep ink navigation, warm white content and emerald actions. Trust comes from visible source, Demo/Live mode, timestamps and separate configuration/connection state. Avoid fabricated live scores, mixed-source totals and decoration that obscures data.

## Product goals

- Let a learner discover, match, import, refresh and inspect one game's source data end to end.
- Show independent ratings, region-specific prices and sampled player counts with provenance and freshness.
- Preserve the rest of the all-in-one workbench and support the complete core Demo journey without credentials.
- Success signals: correct edition imported, repeated import creates no duplicate, partial source failures preserve usable data, keyboard/mobile users finish the flow, restart preserves local data.
- Boundaries: no new account system, automated cloud project changes, automatic SteamDB scraping or unlabeled experimental data endpoints.

## Personas and jobs

- API learner: understand what a source returned, how it maps and why a request failed.
- Game curator: compare editions/platforms, correct a mapping and inspect price history.
- Keyboard/screen-reader user: search, review candidates and confirm without pointer-only controls.
- Mobile/slow-network user: inspect cached details and retry one failed source without losing the page.

## Information architecture

- Existing top-level navigation is preserved. Games gains Library, Discover/import and Sync jobs.
- Game detail has Overview, Ratings, Prices and Sync activity; Overview contains player/news blocks and a Data sources drawer.
- Proposed hashes are `#games/library`, `#games/discover`, `#games/jobs` and `#games/{id}/{section}`. `#games` remains a compatible library entry. These require a future parser change; current navigation does not implement them.
- Preserve search, page, mode, country and currency on return; mode changes cannot silently switch records or reuse another mode's data.

## Design principles

- Provenance is part of the data: source, scope, mode and freshness stay beside each value.
- Confirmation is required for the first cross-source mapping; title similarity only suggests candidates.
- Local details render before network work. One source failure is a local state, and retained values keep their original timestamps.
- Distinguish missing from zero, unknown from disabled, configured from verified, historical low from actual history.

## Visual language

Reuse Section 2 tokens, typography, 4px spacing scale, shapes and Section 3 layout. CSS token ownership stays in `web/frontend/src/App.css`; no parallel theme. Existing `--shadow` is `0 8px 24px rgba(16,35,31,0.06)`. Covers are source images with a fixed-size text fallback; icons remain inline SVG. Existing 160ms interaction transitions and reduced-motion support apply.

## Components

- Existing: `Surface`, `Dialog`, `StateMessage`, `ModeBadge`, `Icon`, game cards/forms and execution details.
- Proposed reusable patterns: SourceStatus (configuration/verification/freshness), RatingCard (metric/scale/sample), OfferRow (shop/region/currency), CandidateComparison (edition/platform/ID confirmation), SyncProgress (per-source state) and HistoryPanel (chart plus data table).
- Proposed components inherit the existing tokens and document loading, empty, unavailable, partial, stale, success and retry states before UI implementation. Component names above are design concepts, not claims about current exports.

## Accessibility

Target WCAG 2.2 AA for new surfaces. All actions have labels and visible focus; status also has text. New touch actions target at least 44px, while existing Section 6's 40px minimum remains a legacy baseline. Dialog closes with Escape and restores focus. Live progress announcements are limited to meaningful state changes. Charts have data tables; source images have useful alt text; no hover-only information. Accessibility and visual compliance require future browser validation.

## Responsive behavior

Validate 375/768/1280px. Retain 244px desktop navigation and document scroll ownership; compact navigation at the existing breakpoint. Lists/details stack at tablet size; mobile offers become cards, controls wrap, long IDs/Chinese text break safely and detail tabs wrap. No nested fixed-height history panel or page-level horizontal overflow.

## Interaction states

Explicit states: loading, zero search candidates, empty library, no rating, no price for this country, source not linked, missing configuration, unverified source, disabled Live, limited historical access, rate-limited, partial failure, stale retained data, queued/running/canceled/interrupted job and successful refresh. Buttons never imply canceling rolls back already committed source results. Safe retries operate on the affected source and retain user context.

## Content voice

Chinese-first labels with stable provider names/IDs. Use “演示数据”“尚未验证连接”“暂无评分”“该地区暂无报价”“历史范围从…开始”“本项目采样期峰值”. Keep error explanations actionable and omit secrets, stack traces and speculative causes. Demo's fixed score must never be labeled a fresh Metacritic score.

## Implementation constraints

Use existing React/TypeScript/Vite, CSS and Go/Gin boundaries. Keep API parsing in `src/api`; new structured catalog DTOs are separate from legacy GameDTO. Add no UI, chart or routing dependency under this draft. Frontend code, tokens and runtime behavior are unchanged in this design-only delivery. Implementation later needs contract tests, actual HTTP/restart scenarios and fresh keyboard/responsive/visual QA evidence; historical screenshots do not satisfy those gates.

## Open questions

- [ ] Product owner: review the recommended single-process game file store and mode-separated workflow; this draft has not been approved for implementation.
- [ ] Source integration owner: verify OpenCritic query authorization, Metacritic data licensing and ITAD endpoint permissions before enabling their conditional Live capabilities. Core Demo remains independent of those conditions.
