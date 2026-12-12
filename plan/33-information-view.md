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
  - the left badge counts the roster's needs plus alerts (`ui-strategy.tsx:364-365`);
  - the cluster tile counts decisions only (`ui-strategy-feed.ts:200`);
  - the Menu has its own dot (`ui-menu.tsx:80`).
- **`worst` ranks only down and degraded** (`ui-strategy-feed.ts:157`), so an island where everything is unknown looks calm.
- **A theme system exists.**
  - `THEMES = ['arcane', 'cockpit']` (`theme.ts`), keyed by `<html data-theme>` in `cmd/game/web/tokens.css`, each light and dark by `prefers-color-scheme`.
  - It is the owner's pick for every page (`game.SettingTheme`, `game/showcase.go:49`), served to visitors through `/api/town` (`internal/play/town.go:240`).
  - `tokens.css` is the only stylesheet with colour literals (`colours.test.ts`).
- **Nothing keeps history:**
  - the feed is an in-memory fold rebuilt from the bridge, and it drops its oldest events (mountain `internal/feed/store.go:22-24,164`);
  - atlas's live frame keeps 50 events (`cmd/atlas/live.go:47`);
  - the game has no last-seen time.

  The game does have Postgres (gamedb, `game/pglog.go`, table `game_events`).
- **Capacity:** `cpucap` and `memcap` are the cluster's allocatable CPU and memory. `diskcap` is persistent-volume capacity (mountain `contract/contract.go:17-20`). Proxmox hosts have no source (plan 32).

## 2. Owner decisions (2026-12-12)

1. **Simple view, details on click, like a tree.**
2. **Layout first; looks are themes on a switch.** All five drawn directions ship as themes: Blueprint, Ledger, Daylight map, Holo bridge, Transit. Blueprint is the default for the information layer.
3. **Scope: the information layer only.** The 3D world (KayKit, terrain, light) keeps its look.
4. **Counts come from observed health only.** When a forge fails, the buildings on it show their own harm, as observed. One fault never adds to a count by cascade.
5. **A turn report on arrival, backed by a persistent history store** (new server work). The full screen became the tree's "since you left" line and dots, with the report one click away.
6. **Capacity is shown, labelled "k8s cluster".**
7. **No new ledger face.** The tree in Places is the ledger.
8. **The cascade waits for plan 32 build step 1** (the machine graph and a pod-to-node edge). It will be modelled in Tinker as cause links, grouped by `claimChain`'s leaf set (Tinker, merged in ukubi-game #602).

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

There is no top bar. The realm row at the head of the tree holds what a top bar would. So plan 24's "the top bar is gone" (decision 11, `24-hud.md:496`) stands.

## 4. The tree

**Rows, top to bottom:**
1. **Realm row:** `✓ 48 · ! 3 · ✕ 1 · ◌ 24` and `◆ 3 need you`. Clicking it opens the k8s cluster stores (CPU, memory, PV disk: used over capacity) in the panel.
2. **"Since you left" line:** `14 h away · 1 down, 2 recovered, 9 deploys`. Clicking it opens the turn report (section 6) in the panel. It shows only after a gap (see the open questions).
3. **Islands (districts):** glyph of the worst state, name, then "not ok / total", or the total when all are ok.
4. **Places (buildings, mills, forges):** glyph, name, a short reason when not ok (`5xx 38% · siege`, `forge · NotReady`), the age of the state, and a dot when it changed since you left. A healthy island's places fold into one "N healthy" row.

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
| ✓ ! ✕ ◌ | the live frame's building health (`/api/town/live`) | observed only; fog is unknown plus none |
| ◆ need you | **one function** next to the `feed.needs` reader (`world-chrome.ts:254`, `needsBundle`) | the left badge, the Menu dot, the cluster tile and the realm row call it; #529 (roster foreman row) calls it too |
| Stores | atlas land lens (`Land.Capacity`, `cmd/atlas/live.go:530`) | labelled "k8s cluster"; no Proxmox host capacity until a source exists |
| Deploys, recovered, went down | the history store (section 6) | |

## 6. History and the turn report

**Store:** a new table in gamedb, `info_history`, through its own migration beside `game_events` (which stays the game's log).
- One row per change: `at`, `id` (the place's atlas id), `rung` (realm, island, place), `from`, `to`, `kind` (health, deploy, pr_merged, alert), `cause_key`, `world`.
- **The writer** is the game server. It folds the live frame it already builds: a health transition is a row, and so is a deploy or a merged PR from the feed it already reads. It deduplicates on (`id`, `kind`, `at`).
- **Retention** is 30 days by default.
- **Last seen** is per owner, kept server side (a row per user), so the phone and the desktop agree. It moves when the owner closes the report or after 60 s in strategy.

**The report** is in the panel, not a new screen:
- the summary (recovered, went down, deploys, PRs merged, need you);
- lines grouped by rung, newest first, each one selecting its place;
- one fault is one line: until the cascade lands, grouped by `cause_key` (the alert's node or target label); after it, by `claimChain`'s leaf set;
- **partial** when the store has a gap, such as server downtime: it says so and does not guess.

## 7. Themes

Five themes join `THEMES` (`theme.ts`), defined as token values in `tokens.css` only:
- `blueprint`, the default for the information layer;
- `ledger`;
- `daylight`;
- `holo`;
- `transit`.

The layout uses tokens only. A theme is colours, fonts, corner radius, row height, and effects (grid, glow, scanlines) as tokens.

**Rules:**
1. **Every theme passes the same checks:**
   - each status hue carries a glyph;
   - the status hues stay apart under simulated deuteranopia;
   - each status hue has 3:1 contrast with the surface;
   - text keeps `tokens.css`'s AA rule (4.5:1).

   Reuse Tinker's `checkTheme` rules where they are the same. The theme test runs over every entry in `THEMES`.
2. **One switch changes the UI and the game's Tinker Theme together.** The Tinker Theme's status looks read the same tokens.
3. **A theme never changes the layout:** the same row height range (24 to 28 px), the same zones, the same glyphs.
4. **Daylight is light only; the other four are dark only.** `prefers-color-scheme` applies only to Arcane and Cockpit.
5. **The switch is the existing `game.SettingTheme`.**

## 8. What changes elsewhere

- **plan 24:** nothing. There is no top bar.
- **plan 29:**
  - U1 (village roll-up) and U2 (coverage as fog) are delivered by the tree;
  - the P1 evening brief is the "since you left" line plus the report;
  - F4 (search) is unchanged.
- **plan 30:** the Places section of the inbox becomes the tree. Stack and slab rules are unchanged. Island health is a tint, never a slab.
- **plan 32:** mills and forges are places in a "Machines" island; their links on select are unchanged.

## 9. Build steps

Strategy files are owned by the session working on plan 30 and the roster (`ui-strategy.tsx`, the inbox). Edits there wait for ukubi-game #529 to merge. New code goes in new files, with mount lines only.

1. **One needs count** (S): the function, its test, and the four callers.
2. **The tree** (M):
   - a new `ui-tree.tsx` plus a pure `tree-model.ts` (order, open rule, fold "N healthy");
   - it replaces the Places section's list;
   - `worst` ranks unknown;
   - tests for the order and the open rule.
3. **The map tint** (S): island tint by worst state; fog dashed.
4. **Themes** (M):
   - the five token sets;
   - `THEMES` and `game.Themes` widened;
   - the theme test over all of them;
   - the Settings switch lists them.
5. **The history store** (M, server):
   - the migration;
   - the writer folding the live frame;
   - the last-seen row;
   - a read endpoint the realm row and the report use.
6. **"Since you left" and the report** (M): the line, the dots, the report in the panel.
7. **After plan 32 step 1:** the cascade in Tinker, and the report grouped by `claimChain`.

## 10. Open for the owner

1. Is the gap before "since you left" shows 2 h?
2. Is the history retention 30 days?
3. Do Arcane and Cockpit stay as themes beside the five, or go?
4. Do visitors see the owner's theme, as today, or their own pick?
