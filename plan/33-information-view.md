# 33 · The information view: one tree, details on click, themes on a switch

Status: draft, 2026-12-12. The decisions in section 2 are the owner's. The build steps are the plan's default.

Design canvas (owner-only, private): https://claude.ai/artifact/VgC3yzjFiH2pTR4gkXbF3B. It has three boards: "Information layer: five directions" (the chosen layout), "Information view" (the busy first mockup, rejected) and plan 32's machines.

Paths are under `ukubi-game/cmd/game/websrc` unless stated.

## 1. Context

The owner asked for a game-like view of the live state of everything: infra, cluster, each app and service. The inspirations are Civilization, Age of Empires and Crusader Kings. It should be beautiful and intuitive.

Most of the parts exist. What is missing is one way to read them:
- apps are buildings with a stack of PR, session and needs-you slabs (plan 30);
- machines are mills and forges (plan 32);
- alerts are monsters besieging their building (plan 29 §6);
- unknown is fog (plan 29 U2);
- a village roll-up (plan 29 U1);
- the cluster and village tiles (`ui-strategy-feed.ts:159-205`).

The first mockup showed everything at once: a top bar, a full turn-report screen and a ledger. The owner found it "too much going on", and the look (round, clay colours, loose padding) "ugly". This plan is the simpler shape the owner chose: a simple view, with details on click, like a tree.

Facts this plan rests on, all checked on origin/main on 2026-12-12:
- **Strategy layout 3 (sv2) is the default** (`ui-strategy-feed.ts:39`). Its left zone holds one roster, the alerts and Places (`ui-layout.ts:126`).
- **Needs you is counted in several places that do not agree:**
  - the left badge counts the roster's needs plus alerts (`ui-strategy.tsx:372-373`);
  - the cluster tile counts decisions only (`ui-strategy-feed.ts:200`);
  - the Menu has its own dot (`ui-menu.tsx:81`).
- **`worst` ranks only down and degraded** (`ui-strategy-feed.ts:157`), so an island where everything is unknown looks calm.
- **A theme system exists.**
  - `THEMES = ['arcane', 'cockpit']` (`theme.ts`), keyed by `<html data-theme>` in `cmd/game/web/tokens.css`, each light and dark by `prefers-color-scheme`.
  - Today it is the owner's pick for every page and every visitor (section 7 makes it each reader's pick) (`game.SettingTheme`, `game/showcase.go:47-56`; `town/public.go:81`), set in the control room (`themeSection`, `ui-control.ts:413-440`, labels in `THEME_WORDS`).
  - `theme.test.ts` requires a light and a dark block for every theme. The wires and the Guard's stone follow the OS scheme only (`tokens.css:5`).
  - The CSP has `default-src 'self'` (`internal/gate/gate.go:247`), so fonts are self-hosted: Jost and JetBrains Mono (`cmd/game/web/fonts/`).
  - `tokens.css` is the only stylesheet with colour literals (`colours.test.ts`).
- **Nothing keeps history:**
  - the feed is an in-memory fold rebuilt from the bridge, and it drops its oldest events (mountain `internal/feed/store.go:22-24,164`);
  - atlas's live frame keeps 50 events (`cmd/atlas/live.go:47`);
  - the game has no last-seen time.

  - The live frame's events are `alert.fire`, `alert.resolve`, `health`, `ready`, `probe` and `graph` (mountain `contract/live.go:96`). There is no deploy or PR kind.
  - The bridge logs every deploy, PR and alert event, and atlas replays them from the start (mountain `cmd/atlas/feed.go:13,53`; `internal/feed/event.go:31,253`).
  - Atlas has Postgres with migrations it applies itself (`cmd/atlas/graph.go:42-66`, `atlas_migrations`).
  - A building's look has no since-time (`town/live.go:40-49`).
- **Capacity:** `cpucap` and `memcap` are the cluster's allocatable CPU and memory. `diskcap` is persistent-volume capacity (mountain `contract/contract.go:17-20`). Proxmox hosts have no source (plan 32).

## 2. Owner decisions (2026-12-12)

1. **Simple view, details on click, like a tree.**
2. **Layout first; looks are themes on a switch.** All five drawn directions ship as themes: Blueprint, Ledger, Daylight map, Holo bridge, Transit. The owner liked Blueprint best.
3. **Scope: the information layer only.** The 3D world (KayKit, terrain, light) keeps its look.
4. **Counts come from observed health only.** When a forge fails, the buildings on it show their own harm, as observed. One fault never adds to a count by cascade.
5. **A turn report on arrival, backed by a persistent history store** (new server work). The full screen became the tree's "since you left" line and dots, with the report one click away.
6. **Capacity is shown, labelled "k8s cluster".**
7. **No new ledger face.** The tree in Places is the ledger.
8. **The cascade waits for a pod-placement source.** No plan schedules one yet: plan 32 says "there is no pod-to-node edge" (`32-machines-as-things.md:180-181`), and its build step 1 does not add one. When the source exists, the cascade is modelled in Tinker as cause links, and the report groups by `claimChain`'s leaf set. Tinker is spike code today (`dev/spikes/projection-vocab/present.ts`) until plan 32's library extraction.
9. **Answers to section 10 (2026-12-12):** the gap is 2 h; retention is 30 days; Arcane and Cockpit stay; **each reader picks their own theme.**
10. **The themes move to ukubi-ui.** The owner reversed ukubi-ui's rule "not shared, on purpose: fonts, radii, colours". Products now harmonise on subtle shared primitives.
11. **Tailwind v4 in the game's web client**, for new components first.

## 3. Layout

Patterns this layout takes from shipped games:
- **The tree** is the outliner in Crusader Kings III and Stellaris. It is a collapsible list of everything you own, beside the map, where a row click centres the map.
- **Worst first, opened on its own** is Civilization VI's notification stack: what needs you leads, and the calm rest folds away.
- **Details on select, in one side panel** is the selection panel of Age of Empires and of most real-time strategy games: the map stays in view.

Strategy layout 3, unchanged in its zones:

| Zone | Content | Rule |
|---|---|---|
| Left (inbox column) | Needs you, then the tree (the Places section) | The roster bundle stays as it is |
| Centre | Map | Islands tinted by worst state; fog drawn dashed; the selection ringed. No count labels on the map |
| Right (panel) | The selected item's details | Key numbers first, then the existing faces as tabs (Logs, Metrics, Thread, PRs) |
| Bottom | Find bar | Unchanged |

There is no top bar. The realm row at the head of the tree holds what a top bar would. So plan 24's "the top bar is gone" (decision 11, `24-hud.md:112`) stands.

## 4. The tree

**Rows, top to bottom:**
1. **Realm row:** `✓ 48 · ! 3 · ✕ 1 · ◌ 24` and `◆ 3 need you`. Clicking it opens the k8s cluster stores (CPU, memory, PV disk: used over capacity) in the panel.
2. **"Since you left" line:** `14 h away · 1 down, 2 recovered, 9 deploys`. Clicking it opens the turn report (section 6) in the panel. It shows only after a gap (2 h, section 6).
3. **Islands (districts):** glyph of the worst state, name, then "not ok / total", or the total when all are ok.
4. **Places (buildings; mills and forges once plan 32 steps 1 and 2 land):** glyph, name, a short reason when not ok (`5xx 38% · siege`, `forge · NotReady`), the age of the state, and a dot when it changed since you left. The age and the dot need the history (section 6), so the first tree ships without them. A healthy island's places fold into one "N healthy" row.

**Order and opening:**
- Worst first at every level: down, then degraded, then unknown, then ok. Within a state, the most recent change first. This fixes `worst` (`ui-strategy-feed.ts:157`), which must rank unknown above ok.
- An island opens on its own when anything in it is not ok. A healthy island stays closed. A calm realm is the realm row and a few closed rows.
- The owner's open or closed choice for an island holds until its worst state changes.

**Click:**
- An island row toggles it and flies the map to the island.
- A place row selects it (the existing subject plumbing: `subjectOf`, `ui-strategy-feed.ts:208`), flies the map there and opens its details in the panel.
- A dot row opens the panel on that place's history.

**Fog:** a fog row says what the place lacks: a probe, a rule or metrics (plan 29 U2).

## 5. Counts: one source each

| Number | Source | Note |
|---|---|---|
| ✓ ! ✕ ◌ | the live frame's building health (`/api/town/live`) | observed only; ◌ counts `unknown` only. `none` (nothing to know, such as a workshop, `town/live.go`) is not counted |
| ◆ need you | **one function** beside `needsBundle` (`ui-strategy-feed.ts:77`; `world-chrome.ts:254` writes `feed.needs`) | the left badge, the Menu dot, the cluster tile and the realm row call it; #529 (roster foreman row) calls it too |
| Stores | atlas land lens (`Land.Capacity`, `cmd/atlas/live.go:530`) | labelled "k8s cluster"; no Proxmox host capacity until a source exists |
| Deploys, recovered, went down | the history store (section 6) | |

## 6. History and the turn report

**The gap** before "since you left" shows is 2 h (section 2, item 9).

**Health history lives in atlas.** Atlas already makes `health` events in its live frame and has Postgres with migrations it applies itself. It persists them:
- a table `health_history` (`at`, `kind`, `id`, `from`, `to`): `kind` is `health` (a transition, written where the frame's `health` event is made) or `beat` (a heartbeat, with no id, from or to);
- on start, atlas seeds the last state per id from the table, so a restart makes no false transitions;
- a `beat` row every minute. `since(t)` reports a gap wherever two beats are more than 3 min apart, and the report then says **partial** instead of guessing;
- retention is 30 days, deleted by atlas.

Island rows are rolled up from their places at read time, so they need no rows of their own.

**Deploys, merged PRs and alerts** come from the bridge's events, which atlas already replays (the feed). The report asks for events since a time. No second copy is kept.

**Last seen** is the owner's last page poll before the gap. The game server already tracks it (`tw.seen`, `internal/play/town.go:290-304`). The server writes it to the game log as one event when a gap of at least the threshold ends: the log is append-only, and the runtime role may insert.

**One read endpoint** in atlas, `since(t)`, returns, in the bridge's own vocabulary (`alert.firing`, `alert.resolved`, `deploy.*`, the PR events: mountain `internal/feed/event.go:31`):
- the health transitions;
- the bridge events;
- the gaps.

The game proxies it the way it proxies `/api/feed` (`internal/play/feed.go`).

**The report** opens in the panel, not as a new screen:
- the summary: recovered, went down, deploys, PRs merged, need you;
- lines grouped by rung, newest first, each one selecting its place;
- one fault is one line, grouped by the alert's node or target label until the cascade exists;
- partial when a gap overlaps the time away.

## 7. Themes and styling

### Themes live in ukubi-ui

- **The source is `themes.json` in ukubi-ui:** seven themes (Arcane, Cockpit, Blueprint, Ledger, Daylight, Holo, Transit), each with a light and a dark block.
- **The generator** is `tools/gen.py`, as it already does for `motion.json`. It emits:
  - `dist/themes.css`: `:root[data-theme="x"]` blocks, with light and dark by `prefers-color-scheme`;
  - a Tailwind v4 preset: the roles as `@theme` variables, the 4 px spacing scale, row heights and hairlines;
  - the Dart values.
- **Role names stay the game's** (`--accent`, `--accent-2`, `--edge`, `--text`, `--text-muted`, `--surface`, `--game-hot`, `--game-energy` and the states). In-flight game code reads them by name. daisyUI's names are not adopted.
- **ukubi-ui's check runs over every theme:**
  - the AA text pairs (4.5:1);
  - each status hue carries a glyph and has 3:1 contrast with the surface;
  - the status hues stay apart under simulated deuteranopia;
  - the light and dark pairs exist.

  These are also Tinker's `checkTheme` rules. Once plan 32 extracts the library, the game's Tinker Theme reads the same roles.
- **The game imports** `@ukubi/ui/themes.css` (it already depends on `@ukubi/ui`). `tokens.css` keeps only what is the game's own: map paper, the Guard's stone, glass, fonts. Since the themes' colours come from ukubi-ui, `colours.test.ts`'s "only `tokens.css` has colour literals" widens to "`tokens.css` plus the vendored `themes.css`".
- **Fonts:** the self-hosted Jost and JetBrains Mono only (CSP `default-src 'self'`).

### Each reader picks their own theme

- **The owner:** `game.SettingTheme`, as today.
- **A signed-in visitor:** their pick is kept in the visitor store (`internal/visitors`, gamedb's `game_visitors`).
- **An anonymous reader:** their pick stays in the browser (`THEME_KEY`, `theme.ts`).
- **Until a reader picks:** the owner's setting is the default, as served today through `/api/town` (`town/public.go:81`).
- **The switch** sits in the reader's settings, not only in the control room. The control room's line "It follows each reader's light or dark setting" (`ui-control.ts:435`) is updated to match.

### Tailwind v4 in the game's web client

Scope: new components first (plan 33's tree, map tint and panel). The old stylesheets move over only when a change touches them, and each is deleted once empty.

Constraints from the sessions that own the HUD and strategy files (2026-12-12):
1. **Dist equality.** Tailwind and `@tailwindcss/cli` are pinned exactly (no caret), with the lockfile committed. Its step runs inside `bun run build`, which CI's `web` job calls. The output must not depend on file order (check the `@source` globs). The generated CSS is committed and reproduced by CI. First, check whether `cmd/game/web/*.css` is bundled into the dist or served raw.
2. **Content scanning.** Utilities are written as literal strings; computed class names are safelisted. A class Tailwind cannot see is not emitted.
3. **Hooks stay.** The HUD fixture and journeys select by ids and semantic classes (`#dock .slot`, `.slot.ult`, `#ask`, `[data-touch]`, …). Utilities go beside them, never instead of them.
4. **Biome 2.6.4** gets `css.parser.tailwindDirectives: true` in `biome.json`, or the generated file is excluded.
5. **The HUD fixture stays stable.** The first PR leaves the old sheets untouched, and a local `dev/hud-fixture.mjs` run proves it.
6. **Budgets.** `dev/budgets.sh` gains a CSS line.
7. **Reduced motion.** Any animation utility has its reduced-motion variant. The one-clock rules are unaffected.
8. **The rule for fleet workers**, written into ukubi-game's CLAUDE.md: "New components use Tailwind utilities with the theme's `@theme` roles. No colour literal outside `tokens.css` and the vendored `themes.css`."
9. **Files in flight.** These wait until their PRs land, and their owners are pinged first:
   - #529: `ui-strategy.tsx`, the inbox, `ui-strategy-feed.ts`;
   - #547: `talk.css`;
   - the game foundation session's dock work: `hud-dock.css`, `ui-dock.tsx`, `ui-fast.ts`, `world-dock.ts`, `ui-radial*`, `ui-people.tsx`, `ui-ask.tsx`.

As built (ukubi-game #616, 2026-12-13):
- Utilities carry the `tw:` prefix (`tw:flex`, `tw:bg-surface`), so stock names such as `.fixed` or `.container` never collide with the old sheets.
- There is no preflight, because it would restyle the old sheets.
- Biome: the Tailwind input sits outside `biome.json`'s includes, and the generated sheet is not linted. This is constraint 4's second option; `tailwindDirectives` is not set.
- The input is `cmd/game/tailwind/app.css`. The output is `web/dist/ukubi-tailwind.css`, linked after `tokens.css`.
- A `data-theme` on an element previews that theme inside it. The control room's theme buttons use this as swatches.

Budget: plan 33's tree and panel are the first users. Tailwind v4 emits only the classes it finds, so the sheet starts small.

## 8. What changes elsewhere

- **plan 24:** nothing. There is no top bar.
- **plan 29:**
  - U1 (village roll-up) and U2 (coverage as fog) are delivered by the tree;
  - the P1 evening brief is the "since you left" line plus the report;
  - F4 (search) is unchanged.
- **plan 30:** the Places section of the inbox becomes the tree. Stack and slab rules are unchanged. Island health is a tint, never a slab.
- **plan 32:** mills and forges are places in a "Machines" island; their links on select are unchanged.

## 9. Build steps

Strategy files are owned by the session working on plan 30 and the roster (`ui-strategy.tsx`, the inbox, `ui-strategy-feed.ts`). Steps 1 and 2 edit them, so they start after ukubi-game #529 merges. New code goes in new files, with mount lines only.

1. **One needs count** (S): the function and its test, called from:
   - the left badge (`ui-strategy.tsx:372-373`);
   - the Menu dot (`ui-menu.tsx:81`, which reads `s.facts.needs` today);
   - the cluster tile (`ui-strategy-feed.ts:200`): it changes from decisions only to the full count;
   - #529's roster row;
   - the realm row, once step 2 adds it.
2. **The tree, without ages and dots** (M):
   - a new `ui-tree.tsx` plus a pure `tree-model.ts` (order, open rule, fold "N healthy");
   - it replaces the Places section's list;
   - `worst` ranks unknown;
   - tests for the order and the open rule.
3. **The map tint** (S): island tint by worst state; fog dashed.
4. **Themes and Tailwind** (M, in two PRs):
   - **ukubi-ui:** `themes.json` (seven themes, light and dark), its generator outputs (`themes.css`, the Tailwind preset, Dart), the checks, and a release.
   - **The game:**
     - Tailwind in `bun run build` (the constraints above);
     - `@ukubi/ui/themes.css` imported;
     - `THEMES`, `game.Themes()` and `THEME_WORDS` widened;
     - each reader's own pick;
     - the CLAUDE.md rule;
     - the CSS budget line.

   Step 2's tree can be built on Tailwind once the game PR lands. Until then it uses the existing sheets.
5. **Health history in atlas** (M, mountain):
   - the migration and the writer at the `health` event;
   - the seed on start, the heartbeat and the retention;
   - `since(t)` with the bridge events.
6. **Ages, dots, "since you left" and the report** (M):
   - the game's proxy of `since(t)`;
   - the last-seen event;
   - the line, the dots, the ages and the report in the panel.
7. **Mills and forges as places**, after plan 32 steps 1 and 2.
8. **The cascade**, after a pod-placement source exists: in Tinker, with the report grouped by `claimChain`.

## 10. Owner answers

All four were answered on 2026-12-12 (section 2, item 9). Nothing is open.
