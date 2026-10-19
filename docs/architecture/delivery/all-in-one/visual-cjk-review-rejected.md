# Visual QA Pass B — REVISE

- Verdict: **REVISE**
- Confidence: **HIGH**
- Reviewed: 2026-10-09, independent focused visual/CJK/readability pass.
- HEAD: `a16e4fee52cf44cf6a974e605e68f47c8f98249b`
- Worktree manifest SHA-256: `6ecccadf42e60413a2b20a270c0615f05df19baee2f46cb1be1e1f7acdb5cdc1`
- Capture JSON: `evidence/visual-capture.json`
- Capture JSON SHA-256: `5ad35863864864b8fdb155ee1d01ae4444c3b1d3881f507cda00cb5c62c08762`
- Reference: repository `DESIGN.md` responsive contract only. There is no external reference image, mock, or pixel-match target; no pixel-diff similarity claim is made.

## Blocking finding

1. **[product] [CJK wrapping] [medium] Games mobile introduction orphans one character.** In `evidence/screenshots/375-games-page.png` and `375-games-full.png`, around y=439–472, the introduction ends the first line with `一个真实模` and places `块。` alone on the next line. This splits `模块` and creates the one-character final line prohibited by the CJK visual gate. The source is `web/frontend/src/pages/GamesPage.tsx:78`. Keep the concluding phrase together with an intentional no-break span, or shorten/rewrite the copy so its final line has a natural phrase. Re-capture the affected page after the fix and judge the final complete fresh packet.

Blocking: **1 product finding; 0 evidence findings.** The verdict applies to the exact capture binding above and does not approve a later edit or capture packet.

## Complete direct image coverage

All **66 PNGs** were opened directly with `view_image` at original detail: ten pages × three widths × top/full pairs (60), plus form/result modal states × three widths (6). Each full image was examined through its below-fold content and bottom boundary. No page or breakpoint was inferred from a sample.

Each cell below records both files, with `W` replaced by the column width: `evidence/screenshots/W-PAGE-page.png` and `W-PAGE-full.png`.

| Page identifier | 375px top + full | 768px top + full | 1280px top + full | Visual observations |
|---|---|---|---|---|
| overview | Opened | Opened | Opened | Metrics reflow; recent runs and revenue remain aligned through the bottom. Chinese body copy has complete glyphs and no clipped baselines. |
| integrations | Opened | Opened | Opened | All 19 provider cards inspected, including the final PayPal row. One/two/three-column reflow; names, configuration names, and wrapped action buttons stay within card bounds. |
| commerce | Opened | Opened | Opened | Product form, all 13 catalog rows, and all 11 orders inspected. Prices, provenance badges, and order controls stay readable; no row collision. |
| billing | Opened | Opened | Opened | All order statuses and eight webhook receipts inspected. Long event names remain inside their rows; confirmed labels retain room at mobile width. |
| notifications | Opened | Opened | Opened | Labels, selector, recipient field, message area, and final submit button remain visible and aligned. |
| ai | Opened | Opened | Opened | Summary form and final action remain inside the panel; no clipped Chinese labels or textarea content. |
| supabase | Opened | Opened | Opened | Auth controls, three action cards, create-record and upload forms inspected through their final controls. Chinese text wraps without isolated final-character lines. |
| files | Opened | Opened | Opened | Upload action and all three download rows inspected. Short pages fit the viewport; matching top/full pixels at compact widths are expected. |
| games | Opened — REVISE | Opened | Opened | One mobile introductory-copy orphan above. Game metadata, footer action wrapping, and pagination are otherwise readable and contained. |
| activity | Opened | Opened | Opened | Entire long execution list inspected to the last row. Labels, timestamps, provenance badges, and result links retain alignment and spacing below the fold. |

| Integration modal captures | 375px | 768px | 1280px | Visual observations |
|---|---|---|---|---|
| `W-integrations-action-form.png` | Opened | Opened | Opened | GitHub Releases title, mode, repository input, close icon, and both footer controls are contained and legible. |
| `W-integrations-demo-result.png` | Opened | Opened | Opened | Expanded result body, DEMO badge, status, sample result, close and rerun controls remain fully within the viewport. |

## Evidence trace and retained strengths

- The capture packet reports `completed: true`, an empty console, and no runtime errors. A read-only check confirmed all 66 recorded image hashes, PNG signatures, and image dimensions; every capture reports loaded fonts and document width at or below its viewport width. The oldest capture is newer than both stylesheet files.
- The compact navigation rail intentionally clips offscreen neighboring navigation items inside its own horizontal scroller. `App.css:742` supplies that scroll container. The document itself does not overflow; active navigation items remain fully visible in each capture.
- Desktop uses the 244px ink sidebar and warm workspace; compact views move navigation above the workspace. Card boundaries, spacing, emerald action emphasis, status labels, and body hierarchy remain consistent across all ten pages and both top/full views.
- The sidebar token buttons use inherited light text (`App.css:165`), and their Chinese labels are visible on the dark surface in all three widths. Main button labels, white primary-action text, close controls, and modal result text show no observed clipping or glyph substitution.
- No tofu, missing CJK glyphs, clipped descenders, black compositor regions, or modal-control collisions were observed. Aside from the Games orphan listed above, the inspected Chinese copy has no isolated final-character lines.
- GitHub's public catalog card has no required-secret warning, while providers that need configuration retain their visible configuration metadata.

## Scope limits

This is the focused rendered visual/CJK pass. It does not assert untested interaction behavior, a full accessibility contrast audit, or pixel equivalence to an absent external reference. Product source, runtime, tests, and dependencies were not modified by this pass; only this report was written.
