# 30 · Strategy command layer: a playable view that finds, asks and acts

Status: draft, 2026-12-03. Decisions below are the owner's; the build map is the plan's default and the owner may
override it.

Design page (mockups, shape F, layout 3): a private claude.ai artifact, owner-only (https://claude.ai/artifact/8tA2LHu5ZSAXrWTkyQFrNK).

Paths are under `ukubi-game/cmd/game/websrc` unless stated.

## 1. Context

The owner wants the game's strategy view to be playable, actionable, usable and efficient. It should take the feel of
mountain's atlas map (islands in a void, a soft camera) and put agent-fleet, llm-gateway, the feed, Forgejo and the
bridge behind one surface.

What is there today (origin/main, 2026-12-03):

- **Atlas map** (`mountain/www/js/map.js`): seven realm hex islands on a flat dark void (`#1c1814`), OrbitControls
  damping 0.08, a 0.7 s smoothstep fly-to on click (`map.js:433`), a panel view offset (`map.js:382`).
- **Game strategy view** (`ui-strategy.tsx`): four zones (Needs you, Map, Subject, Feed), Tab to enter, owner only.
  The camera is MapControls over the disc (`world-scene.ts:384`). Characters, answer cards, residents, telemetry faces
  and the read-only feed work. There is no way to order an errand, no Forgejo action, no gateway use, and the feed
  polls.
- **Core browser allowlist** (`agent-fleet/core/internal/agentsvc/authz.go:104`): 4 decision and 9 character RPCs.
  Sessions, Invoke, Open and proposals are refused for the game.
- **Feed** is an in-memory fold of the bridge in atlas (`mountain/internal/feed`). The game reads it through
  `internal/play/feed.go`. The bridge carries forge PR, issue, review and run events in; it does not push or tag.
- **llm-gateway** is in-cluster only. The game uses it server side for voice. There is no RAG anywhere.
- **Duplication:** thread text lives in core and in bridge plus atlas; PR threads are folded twice; there are three
  "needs the owner" lists (feed needs, cards, proposals); the game has two auth paths.

The owner's pain: too many tabs, windows too small, hard to find information.

## 2. Owner decisions

- **Geography:** the game's own (disc, villages, buildings). Strategy takes the atlas camera feel (damped pan,
  fly-to, re-centre beside the panel) and its "quick understanding through basic blocks".
- **Shape F, miniature on its stack.** Each building is its real kit model as a miniature, with a stack of slabs on
  it. Slabs run bottom to top by urgency: violet open PR, teal agent session, amber needs you (the game rule in
  hud-build H-4). Five slabs at most, then "+N". Health stays on the building (ring, smoke or fire, grey).
- **Islands over the disc.** Districts lift into islands on a void.
- **Layout 3 (desktop):** inbox on the left (needs you, one list), map in the centre, one wide resizable panel on the
  right (clamp 440 to 680 px, drag edge). "Open metrics or logs" goes full width over the map: four real-size charts
  with hover, logs in 13 px mono with filter, levels, follow and wrap.
- **Bottom ask bar is agent central, the control center.** It finds and jumps locally with no LLM. Anything else goes
  to agent central, which lives in agent-fleet, in the same standing character as ops-lead. It reaches the game's verbs
  through the sidecar tools. Owner writes come back as decision cards.
- **One world, two zoom levels.** Strategy uses the town's real layout (`/api/town`), real kit models and the
  existing town looks. Exploration gets twins of the strategy marks: teal builder units (exist), violet scaffolding
  per open PR (new), an amber marker on a building that needs you (new). One live frame per building feeds both views.
- **Tab switch:** instant on Tab, with a 0.6 s animation. The camera rises, the land falls away, districts lift
  into islands, stacks grow, scaffolding folds. Tab again reverses it.
- **First verbs:** find information, start work on a repo or PR, reply in feed threads, act on PRs, ask the world.
- **Spine:** core owns conversation (an entity table). The feed is a disposable read model (ukubi-docs
  `plans/2026-11-29-fleet-channel.md`).
- **RAG is gated and moved to its own later plan.** It must pass a known-answer eval (about 30 questions) before it
  answers anything. Until then agent central uses tools over live sources.
- **Forge writes are Forgejo deep links under the owner's own session** (authentik SSO). The game shows CI, review
  verdict and diff stats, and links to Forgejo for review and merge. No forge token for writes lives in core or the
  game server. The merge tap in Forgejo is the confirm.

## 3. Build map

### Corrections found while planning

- The browser has no `WatchDecisions` stream. The inbox polls `ListDecisions` every 20 s (`ui-live.ts:58-66`,
  `world-fleet.ts:221`). `WatchDecisions` sends only `{version, changed_ids}`, so later it can trigger the same read.
  Cards carry no repo field in the game types yet (`town-types.ts:177-212`).
- The game server already places its own threads' pending decisions on buildings (`internal/play/agents.go:27-66`,
  `card.go:70 needsBy`). The browser join adds the owner's cards and dedupes by `threadId#seq`.
- Metrics and logs in the game panel come from atlas telemetry (`atlas.telemetry.v1`), not from core RPCs. Core has
  two more readers of the same Prometheus and Loki (sidecar `CoreService.QueryMetrics`/`ViewLogs`, console
  `DashboardService.QueryMetrics`/`QueryLogs`). This plan adds no fourth reader. Consolidating them is out of scope.
- `PostToCharacter`, `WatchSpeech` and character start and stop are already in `surfaceCalls` (`authz.go`). The ask
  bar needs no new surface call.
- infra-bootstrap is needed for G1 (I1, infra-bootstrap #675): a `game-reader` row in `ansible/playbooks/forgejo-tokens.yml` (scopes
  `read:repository,read:issue`, like bridge-reader at `:76-79`) and a CNP `toCIDR 192.168.1.214/32` port 443 in
  `gitops/platform/ukubi-game/ciliumnetworkpolicy.yaml` (default-deny egress; same shape as `gitops/platform/forgejo-ci/ciliumnetworkpolicy.yaml:92-96`).
- Agent central is ops-lead widened in place, plus `speak`. The "No speak" comment (`ops-lead.yaml:11-12`) is stale:
  a game client consumes speech now (`world-characters.ts:488`). No new vault, no second 1.5 Gi pod. The new pin
  needs one stop and start of ops-lead. `list_sessions` is dropped (outside `sidecarCeiling`, agent-written text).
- Rule of Two (agent-fleet ADR-0086 section 2): ops-lead stays B and C. Its triggers are T0, so it may hold tools that return untrusted text (ADR-0084 A11); PR and thread content stay out of its scope and go to a spawned worker.
  Questions about PR content go to a spawned worker. The injection test targets that path.
- Definition widening is `core/internal/definitions/widen.go` `Widens()` (agent-fleet ADR-0084 section 3). The
  `speak` tool makes it true, so the re-pin is explicit.
- three.js is 0.186.1. Keep `MapControls` (an OrbitControls subclass). `makeRig.easePose` already eases 600 ms
  smoothstep (`world-scene.ts:401-433`). The atlas feel is damping 0.08 plus `setViewOffset`, about 10 lines.
- Scale: 76 buildings in 8 districts. A building is about 9 px at full overview, and scale-up caps at x1.6. So zoom
  has levels of detail: far shows islands with one summary stack each; district zoom shows per-building stacks.
- Cut: forge OAuth2 PKCE in the browser (a third browser auth path), and RAG leaves this program. Per-PR CI is
  fetched only when a PR card opens.
- ADR refs always name the repo: agent-fleet ADR-0086 is the Rule of Two; infra-bootstrap ADR-0086 is Agent Vault.

### Technical shape

Four owners, no new service.

| Thing | Owner | Read by |
|---|---|---|
| Town layout, building health, open-PR count per building | ukubi-game `/api/town` and `/api/town/live` (PRs from Forgejo, reader token) | strategy and exploration |
| Needs count per building | browser join of the cards the inbox already holds | strategy and exploration |
| Conversation (entity threads), cards, characters, sessions | agent-fleet core | game feed zone, agent central |
| Metrics, logs | atlas telemetry (existing) | game panel; agent central through core sidecar tools |
| Forge writes as the owner | the owner's own Forgejo session: deep links | game PR panel |

- **One scene, two poses.** `world-strategy.ts` owns `islandPose(t)`. Island plates are hex sets (BFS 2 rings from
  each district's buildings and streets, a 1-hex moat, one merged mesh per island). Lift is
  `H*(0.6+0.4*hash(civ))`. Building matrices are offset by the lift (76 `setMatrixAt`, during the transition only).
  G4 snaps t=1; G8 animates t.
- **Stacks:** one InstancedMesh for slabs (instanceColor violet, teal, amber; five then "+N" as card text), one for
  scaffold levels, one octahedron for the needs marker. Rebuilt only when a live frame arrives. A GPU `uMix` uniform
  through `onBeforeCompile` (the `world-scene.ts:167` pattern).
- **Transition:** same clock as `rig.easePose`. Zoom interpolates in log distance. The land fades by alpha-hash and
  sinks (it stays opaque, so no sorting). Fog and background lerp to `#1c1814`. `camera.layers` drop the land at
  t=1. Buildings stay opaque. Every shader variant compiles at load (`warmSight` pattern, `world-scene.ts:292`),
  which avoids a first-Tab stutter. That stutter is the top risk.
- **Camera:** damping only in strategy, off while easing, and pointerdown cancels the ease.
  `setViewOffset(w+p,h,p,0,w,h)` in the `frame()` resize path (`world.ts:3750`) and on panel drag. Pan is clamped.
- **Labels:** reuse `world-cards.ts` `tierAt` and `declutter`.
- **Charts:** atlas already returns 60 to 72 points per window. Add a 7 d window (step 2 h). No LTTB. Ticks use a
  nice 1-2-5 step. Logs keep a 2,000-line ring, use `content-visibility:auto`, and follow only at the bottom.
- **Server (G1):** `internal/play/forge.go` is a Forgejo client (it also serves G6). Its cache is copied from `graph`
  (`town.go:502-593`: 15 to 60 s refresh, single-flight, stale on error). The live frame gains `prs map[string]int`
  (never null) and `forge "ok"|"off"|"stale"`. It is not added to `PublicLive`. It is keyed by the `repo:<name>` node
  (`town.Resolver`); apps that deploy from infra-bootstrap do not inherit its count. Config: `--forgejo` and
  `UKUBI_GAME_FORGEJO_TOKEN` (add to the env list the public-config refusal check reads, `cmd/game/config.go:116`), helm `envFrom` optional. The sim forge
  (`mirror/github/forge.go`) gains the `issues/search` route.
- **PR panel (G6):** `/api/town/card` gains `prs` (at most 10: number, title, `html_url`, CI, review, +/-, files),
  fetched when the card opens. Links open Forgejo in a new tab. Text nodes only.
- **Client modules:** `town-marks.ts` (pure `marksOf(live, cards, units)`, with one test), `world-strategy.ts`,
  `ui-inbox.tsx`, `ui-panel.tsx`, `ui-bar.tsx`. `ui-strategy.tsx` becomes the shell. Rule: each PR leaves `world.ts`
  with net lines at or below 0.
- **Dark launch:** `?sv=2`, persisted in localStorage. The old view stays default until the owner looks. G9 flips it.
- **Agent central (F5, G12):** `ops-lead` plus `speak`, with an ADR-0084 note. The bar posts with `PostToCharacter`
  and reads `WatchSpeech`. Answers show in the bar's drawer with links that fly the map to a place. Code mode (a CLI
  over the sidecar) is deferred until a measured multi-call turn is too slow; it would also widen `tools.allow`.
- **Checks:** typecheck and unit tests per slice. A prompt-injection test: a PR body with an instruction must not
  cause a write without a card. A hands-on look on the final commit, desktop and phone emulator. A 60 fps budget on
  the owner's desktop with all stacks.

### PR sequence

| # | Repo | PR | Dep | Size |
|---|---|---|---|---|
| M1 | mountain | docs(plan): plan/30 strategy command layer | none | S |
| I1 | infra-bootstrap | feat(gitops): game egress to Forgejo and game-reader token row (infra-bootstrap #675) | none | S |
| G1 | ukubi-game | feat(play): open PR counts per building in the live frame | I1, owner mint | M |
| G2 | ukubi-game | refactor(websrc): move strategy wiring out of world.ts | none | M |
| G3 | ukubi-game | feat(websrc): per-building marks from live frame and cards | G1 | S |
| G4 | ukubi-game | feat(strategy): islands, stacks, zoom LOD, damped camera (`?sv=2`) | G2, G3 | L |
| G5 | ukubi-game | feat(strategy): inbox, wide panel, bottom find bar (`?sv=2`) | G2 | L |
| G6 | ukubi-game | feat(strategy): PR panel with CI, verdict, Forgejo links | G1, G5 | M |
| G7 | ukubi-game | feat(strategy): full-width metrics and logs | G5 | M |
| G8 | ukubi-game | feat(strategy): 0.6 s Tab transition | G4 | M |
| G9 | ukubi-game | feat(strategy)!: layout 3 default, drop desktop zones and lens bar | G4 to G8, owner look | M |
| G10 | ukubi-game | feat(world): scaffolding and needs marker in exploration | G3, G9 | M |
| F1 | agent-fleet | docs(adr): entity calls join surfaceCalls (0082 section 7, 0084 A10; agent-fleet #489) | none | S |
| F2 | agent-fleet | feat(core): entities table keyed by subject (000047) and read | F1 | M |
| F3 | agent-fleet | feat(core): owner post reaches attached session (spike first) | F2 | M-L |
| F4 | agent-fleet | feat(core): fork through confirm page, fenced brief | F2 | M |
| G11 | ukubi-game | feat(strategy): entity threads with replies in panel | F2, F3, G5 | M |
| F5 | agent-fleet | feat(definitions): ops-lead speaks (agent central), ADR-0084 A11 (agent-fleet #488); injection test moves to G12 | none | S |
| G12 | ukubi-game | feat(strategy): ask bar talks to ops-lead | F5 release, G5 | M |
| later | mountain, ukubi-game | feed_post writes core entities; drop the atlas feed forward | F2 | M |
| later | ukubi-game | phone bottom sheet; drop old zones | G9 | M |

Three lanes run in parallel: game (G1 to G10), fleet threads (F1 to F4, then G11), agent central (F5, then G12).
One PR per concern, a fresh review for each, merge on green CI and review. G9 merges only after the owner's
hands-on look (desktop and phone emulator).

### Owner actions

1. Merge I1, or confirm the coordinator grant covers it.
2. Create the Forgejo user `game-reader`, give it read access to the town's repos (infra-bootstrap included: the playbook verifies against it), and run
   `forgejo-tokens.yml -e mint=game-reader`.
3. Approve agent-fleet PR CI when asked. After F5 releases, stop and start ops-lead (new pin).
4. Take the hands-on look before G9.

### Defaults taken (the owner may override)

- Agent central is ops-lead plus `speak`, not a new definition.
- infra-bootstrap's PR count appears only on its own repo building, not on every app it deploys.
- The ask bar's thread key is `ask`. Agent central leaves PR and thread content to spawned workers (Rule of Two, ADR-0084 A11).

## 4. Open

1. The meaning of "W8 / 2D shapes" is unconfirmed.
2. Mobile layout: layout 3 falls back to a bottom sheet. It is designed after desktop ships.
3. RAG: a corpus (journal, plans, ADRs, PR and thread text), a batch indexer and a 30-question eval. It gets its own
   plan after this program.
