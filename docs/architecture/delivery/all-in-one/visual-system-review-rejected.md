# Visual QA Pass A — design system and functional review

VERDICT: REVISE  
CONFIDENCE: HIGH  
REVIEW DATE: 2026-10-09

The console implements the intended ink/emerald developer workbench with real React DOM, inline SVG, shared components, and CSS tokens. All ten pages reflow across the three requested widths. Two keyboard accessibility defects block approval; no screenshot integrity or responsive layout blocker was found. This records the rejected pre-fix build only.

## Exact reviewed binding

- Git HEAD: `a16e4fee52cf44cf6a974e605e68f47c8f98249b`.
- Source manifest SHA-256: `6ecccadf42e60413a2b20a270c0615f05df19baee2f46cb1be1e1f7acdb5cdc1`.
- Capture packet: `evidence/visual-capture.json` as read for this pass.
- Capture packet SHA-256: `5ad35863864864b8fdb155ee1d01ae4444c3b1d3881f507cda00cb5c62c08762`.
- Reference: repository `DESIGN.md`; no external brand, mock, or exact pixel target. This is a learning console, without a blog integration requirement.
- Review was read-only apart from this artifact. No code, runtime, captures, or tests were changed or run by this reviewer.

## Direct image coverage

All 66 packet PNGs were opened directly with `view_image`: 30 fixed viewport captures, 30 full-page captures, and six dialog captures. Full-page images were inspected for below-fold sections; paired fixed captures supplied readable top detail for long pages.

| Page | 375×900 + full | 768×900 + full | 1280×900 + full | Observed content |
| --- | --- | --- | --- | --- |
| overview | inspected | inspected | inspected | Metrics, recent runs, separate Demo/Live revenue |
| integrations | inspected | inspected | inspected | All 19 provider cards, configuration names, public GitHub, action buttons |
| commerce | inspected | inspected | inspected | Product form, catalog, captured orders |
| billing | inspected | inspected | inspected | Paid/canceled orders and webhook receipts |
| notifications | inspected | inspected | inspected | Mode/provider selectors and message form |
| ai | inspected | inspected | inspected | Mode, summary textarea, submit action |
| supabase | inspected | inspected | inspected | Auth, module cards, record and storage forms |
| files | inspected | inspected | inspected | Upload affordance and three download rows |
| games | inspected | inspected | inspected | Search, CRUD card, price/edit/delete, pagination |
| activity | inspected | inspected | inspected | Complete long run list and result disclosures |

Dialog images directly inspected under `evidence/screenshots/`: `375-integrations-action-form.png`, `375-integrations-demo-result.png`, `768-integrations-action-form.png`, `768-integrations-demo-result.png`, `1280-integrations-action-form.png`, and `1280-integrations-demo-result.png`.

## Findings and blocking items

1. **[product] [keyboard accessibility] [medium] Shared Dialog permits focus to leave the modal.** In the reviewed source, `web/frontend/src/components/ui.tsx:114` initially focuses the dialog container, while the Tab handler at lines 117–129 only wraps focus when it is already on the first or last queried control. Initial Shift+Tab therefore leaves the modal. The query includes disabled controls: while ActionDialog's final submit is disabled during execution, Tab from the preceding enabled close button skips that endpoint and reaches background controls. Background DOM is not inert. Fix by calculating enabled, visible tabbable elements, handling container/outside focus and both boundaries, and preventing background focus while open. Retain Escape and focus restoration. This is source-established; the existing browser receipt proves Escape but does not cover containment.

2. **[product] [keyboard accessibility] [medium] File upload cannot be initiated through normal keyboard navigation.** In the reviewed source, `web/frontend/src/pages/FilesPage.tsx:56` renders a nonfocusable label around `<input hidden type="file">`. The hidden input is absent from the tab sequence and the label has no keyboard activation semantics. The prominent upload control visible in all three Files captures is consequently mouse-only. Fix with a real named button opening the file input, or a focusable native file input with a visually hidden treatment. Preserve the 40px visible target and show the focus ring on its visible affordance.

BLOCKING: both product findings. No additional evidence blocker.

## What is good

- `App.css` centralizes the design colors. Shared `Surface`, `ModeBadge`, `StateMessage`, `Dialog`, and `ExecutionDetails` establish repeatable anatomy; these are real rendered controls and content.
- Desktop uses the specified 244px navigation column. At 768px and 375px navigation becomes a horizontal scrolling rail, provider grids reflow, Commerce and Supabase sections stack, and action rows stay within document width. Packet geometry and actual pixels agree on the absence of page-wide horizontal overflow.
- Demo/Live badges use readable text and stay attached to results, revenue, and orders. Public/configured/not configured labels describe configuration without claiming a connection. GitHub is public without a required token.
- ActionDialog defaults to Demo and disables Live when metadata disallows it. Provider cards show required environment variable names. Captures and source do not expose provider credentials; Admin token and Supabase password inputs use password controls.
- Results display status, duration, summary, and returned items. ExecutionDetails restricts result URLs to HTTP(S) and uses safe external-link attributes. Activity shows all runs in timestamp order.
- Inline SVG inherits foreground color; navigation has accessible names and `aria-current`; common buttons have 40px minimum targets. Reduced-motion CSS is present. Dialog form/result layouts fit all captured widths.

## Evidence and limits

All 66 image hashes, PNG signatures, and dimensions were independently checked against packet entries without discrepancy. Source manifest entries matched current files when checked. The earliest capture mtime was `1791529190`, later than the latest manifest source mtime `1791528989`. Packet runtime-errors and console fields were empty.

The browser smoke receipt contains 83 command records plus 11 explicit passing assertions (94 total records), covering game creation/edit/price, commerce payment, provider selection, live GitHub results, Escape, full Activity history, file byte equality, and hash navigation history. These support behavior, but do not prove keyboard containment or keyboard upload activation. No browser actions or tests were rerun by this reviewer. CJK typography precision belongs to the separate focused Pass B.

Root reported it is fixing both defects. Any approval requires fresh captures and an independent review bound to that later source manifest; this artifact grants no approval to a subsequent build.
