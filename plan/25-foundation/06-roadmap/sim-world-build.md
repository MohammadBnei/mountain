# sim-world and placement build plan

**Status.** Draft 2026-11-15, for owner approval. As of 2026-11-30: W1 to W3, W5, W5b, W7, T1, T2 and O1 landed; W6
landed in part (fight and mobs in `internal/sim`); W4 is open for roads only (W4-e). W8 is replaced by the M lane of
"Program 2026-11-30" below, which the owner validated on 2026-11-30 (rows G-01 to G-24 in `decisions.md`). It sequences the two ADRs (`../04-architecture/sim-world.md`,
`../04-architecture/placement.md`) and their doubt rounds (`../05-doubt/`). The owner confirmed: no solo mode (the
laptop runs the realm), pure ranked generators rewritten incrementally, keep-last-good on a derived collision, a
layered nav graph, and the composer on the server only.

**Shape of every phase** (`ui-core-build.md`, the agreed workflow shape):
- build fan-out on disjoint files, with fast suites in each lane;
- one integration;
- the safety net once (`../04-architecture/tests.md`);
- one fix agent per round;
- the PR, a fresh review, then the merge on the owner's word.

Builders read `../04-architecture/charter.md`. Decision records go to `decisions.md`.

**Standing proofs.**
- The full Go suite (`go test ./...`, with `codecheck`) runs before any merge.
- The dist stays byte-identical under bun 1.4.x.
- From W1 on, the gc-against-WASM golden runs in CI.
- Each phase names its own proof (laws, determinism, a playthrough). A phase that changes feel is played by hand before the merge.

**Test safety: moving the world must never mean hours of test fixes.** Counted on ukubi-game `main`:
- the 9 browser gates mostly look places up by id (`aim-gate.mjs:136`), with 4 literal-coordinate lines;
- 15 Go test files use literal hexes or x/z, most of them physics tests on synthetic grids;
- the 5 snapshot goldens (`internal/land/testdata/golden-*.json`, read only by `land_test.go:46-50`) exist to prove
  the Go land build matched the old TS copy float for float (`land_test.go:20`). That port is done; they now only
  forbid the world from moving.

The rules:
1. **Tests ask the stage.** `stage.Find(path|query)` in Go and `__world.find(query)` in journeys, never coordinates.
   Exposed tests migrate in W2, before the world moves.
2. **No snapshot goldens of the world.** The 5 land goldens are deleted at W3. What stays: the gc-against-WASM
   determinism golden (synthetic inputs, not world-shaped) and law tests (no collision, roles present, reachable,
   order-free), which hold however the world moves.
3. **A frozen test world.** The fixture worlds (`world-land.fixture.json`, `yard-fixture.json`, `disc-fixture.json`,
   `fiction.json`) are inputs and stay: the journeys run on them. Only the world laws run on the live stage, and
   they check laws, not places.
4. **A count before each phase.** Every test touching the world is classed as synthetic, query-by-id or
   literal-position. The phase's plan states its migration size.

## W0 · Spikes (throwaway branches, in parallel)

| Spike | Partial implementation | Answers |
|---|---|---|
| S1 placement | Composer, ranks and law 1 on a toy space (a pinned village, rooms derived from one app, a sunflower decor rule); then the real halls-and-ramps generator ported against massifs | Does pure ranking hold on real stages, at what cost |
| S2 nav | Layered (hex, floor) graph read from today's disc (tunnel floors, decor solids), a search from the spawn, timed on the 2× disc, compared with the rider route | Bet 2: cost and false answers |
| S3 visual | Style spec for one family (trees and rocks) behind a URL flag: weighted variants, zoom stops; flag off leaves the page as it is | Per-frame cost, spec size |
| S4 test safety | The full test count, plus a `Find` prototype with 2 gates migrated | W2's migration size |

Each spike writes `07-spikes/<name>.md` with its numbers. The plan is adjusted before W1 starts.

## W1 · Proof of determinism (small, main thread)

- Exp and Hypot join `internal/ptrig`.
- The lint bans every `math` function with an assembly path.
- `town/`, `internal/land` and `internal/combat` join the exact set.
- A CI test runs the same inputs through gc and the TinyGo WASM and compares `Float64bits`.
- **The same PR deletes the 9 GPU gates** and `dev/ci-local.sh --gates`, with the one-line ledger per gate check, their
  wiring (`__world` hooks no journey needs, `gate-stack.sh`, `found-gate.mjs`, comments, `CLAUDE.md` lines), keeps the
  HUD fixture's surface-table rows, fixes its `bun install` step, and adds the bundle and WASM byte budgets
  (`../04-architecture/tests.md`).
- **Behaviour:** none (bit-exact by construction). **Proof:** the golden plus a mutation (put `math.Exp` back, and
  the test fails).

## T1 · One clock (with W2)

- Every clock read in the page (96 `performance.now`/`Date.now` reads across about 10 files, and the 31 timer sites)
  goes through one injected clock, as the HUD's `UiClock` does.
- The realm's step channel becomes an endpoint behind the `teststep` build tag (release answers 404). In step mode its
  ticker stops and every other ticker goes through the same clock. `advance(ms)` steps its ticks and the page's fixed
  frames together.
- CI splits into the per-PR fast path and the nightly slow path (`../04-architecture/tests.md`).
- **Proof:** a stepped boot on the fixture world gives the same state twice.

## T2 · Browser journeys (after W3)

- 6 to 10 scripted journeys, desktop and 390 px, on the real game and realm in `--dev`, the frozen fixture world and
  the shared clock: boot and enter; ride to a house, enter, talk, leave; the map; one fight; a phone tap route; a
  panel open and close. Each checks for console errors.
- The QA helper (screenshots per step, no pass/fail).
- **Budget:** the whole CI net under 60 s. A red run is a real bug.

## W2 · The stage core

- **First, a small test cleanup** (spike S4's count, under the tests ADR's rules; its 70-hour estimate assumed
  migrating everything and no longer applies):
  - the 18 snapshot tests are deleted, not migrated;
  - literal-position tests that pin world details are deleted; synthetic physics tests stay;
  - `openSpot(land)` replaces the `openX, openZ` constants (`internal/physics/walk_test.go:12`, 50 uses), one edit;
  - the about 75 id lookups stay as they are;
  - `Find` in Go and `__world.find(query)` in the page, and the law harness.

- **Composer:**
  - typed prims at paths;
  - ranks by strength;
  - references, payloads and variants;
  - position as hex plus face with an optional sub-hex offset, and world units derived in one function.
- **Registry rows:** schema rows for prim kinds, hex kinds, pieces and models. The `WorldModel` row splits into stage
  and gameplay fields (the look fields wait for W5).
- **Source:** the `Element` projection of atlas, plus the kind registry replacing the switch at `town/place.go:115-128`.
- **Pins:** seeded from both of today's placers, the logged `LayOut` plan and `town/placement.json`.
- **Law 1:**
  - pin against pin fails the build;
  - a derived collision keeps the last good version and files a proposal;
  - a build report lists every masked and dropped prim;
  - `freeNear` goes.
- **Proof.** Law tests and a shuffled-input test (no dependence on id order). Optional: one temporary check that the
  composer, fed the seeded pins, places what today's code does, deleted after the merge.
- **Behaviour:** none visible. The logged layout stops being the source of truth.

## W3 · Server-built land, streamed

- The game server builds each space whole, using today's land build for now.
- It cuts the result into `WriteHex` chunks with ids per space version, plus the strategy overview (hex graph, low-res
  height and biome, zones, placements, portals).
- The page streams chunks and the overview and no longer builds land.
- `Place`, `hex` and the land build leave the WASM, which keeps `Step` and nav.
- The town page, `cmd/townpin` and the old district layout retire.
- The 5 land snapshot goldens and their TS parity tests are deleted.
- **Proof:**
  - a look at the world page before and after, at the same pose;
  - load traces against `01-baseline/load-profile.md`;
  - the WASM size.
- **Behaviour:**
  - The first load needs the server.
  - A land change lands on the next reload, unchanged.
  - The realm's land hash becomes the space version.
- **Owner check:** a reload on desktop and on the phone, timed.

## W4 · Generators, one rank at a time (repeated rounds)

- **Ported in rank order, one round each:**
  1. tunnel entrances inside houses (removes today's inversion);
  2. the wilds' centres;
  3. fun props;
  4. massifs;
  5. pits;
  6. tunnels (halls and bores under the land);
  7. caves, with their mouths on their massifs;
  8. roads and the rest;
  9. decor rules last: the golden trails, sunflowers and grass.
- **Each generator:**
  - reads only stronger ranks;
  - emits its connectors as nav edges;
  - is pure, with a shuffled-input test.
- **First, tunnel entrances move inside their houses** (a stair or trapdoor in the interior). The surface ramps and
  their inversion against massifs go (spike S1, S4). Cave mouths stay on their massifs.
- **Proof per round:** the law tests, and the owner plays it (massif trailhead reach, tunnel mouths, spirals). No
  snapshot golden.
- **Behaviour:** the land may shift where the old pipeline's hidden order differs from the ranks. Each shift is named
  in its PR.

## W5 · The visual axis (in parallel with W4: page files only)

- **The style spec:**
  - rules with filters over kind and tags;
  - expressions for zoom, quality tier, theme variables and attributes;
  - weighted variants seeded by position;
  - themes as stylesheets.
- A keyed patcher onto the three.js scene.
- **Old tables become style rules:** the look halves of `KINDS` (`world-hex.ts:84`, `world-build.ts:39`), `modelOf`,
  `DECOR` and `Model.Far`.
- Picking moves from rendered meshes to footprint colliders. The decor budget (`pickDecor`) reads the chosen
  variant's triangles.
- No sway in v1 unless a BatchedMesh shader patch is costed; zoom stops only for scale and tint (spike S3).
- **The glTF import pipeline:** a schema row with the footprint taken from the mesh, plus a visual asset.
- **Proof:** a second theme renders with no new stage version; the owner looks at both.
- **Owner check:** a look at both themes, and one imported model placed by a pin.
- **W5b (split out, decision W5-a), landed #277:** the imported file is served beside the kit and drawn near and far; then the
  owner check above.

## W6 · The sim package and the layered nav graph

- **The `sim` package:**
  - `Step` with the ship, the lunge and the auto-hop in it;
  - fight and mobs pulled out of `internal/realm`;
  - the realm builds all of it, and the WASM builds `Step` and nav.
- **Nav:** the two-level nav on the layered graph, with (hex, floor) nodes, generator connectors and decor solids
  narrowing passages. It replaces `Coarse`, which cannot enter tunnels and refuses every portal ramp (spike S2).
  Every connector gets the rider-radius check on its ground side.
- **Law 2:** every addressable prim reachable from the spawn, checked in the build. Its cost is measured on the 2× disc
  first.
- **Proof:**
  - law 2 with a seal-a-door-with-decor mutation;
  - the sim golden (frames over seeds);
  - the step bench against `01-baseline/step-bench.md`;
  - law 2 with a mutation (a rock that blocks a door fails the build).
- **Behaviour:** the TS ship, lunge and hop copies are deleted, so their feel must match. **Owner check:** a ship
  flight and a fight.

## W7 · Spaces

- One realm instance per (space, version), each with its own tick, bodies and mobs (one lock, W7-a), and the old one drains.
- Interiors and the underside become shared instances (payloads), with their own colliders.
- Snapshots become binary deltas: interest filtering for bodies, and strategy interest by zoom (units grouped per hex
  or region at map scale).
- **Proof:**
  - two pages in one interior see each other;
  - snapshot bandwidth at 50 bodies against the doubt round's 7 Mbit/s figure;
  - the drain test.
- **Behaviour:** interiors and the underside are no longer private. **Owner check:** two players inside one house.

## W8 · Input replay

Replaced 2026-11-30 by the M lane of "Program 2026-11-30" below (decision G-02 supersedes W8-a). The two-phone test
becomes the shadow test (`shadow-test.md`).

## O1 · Traces where time goes (after W3; owner, 2026-11-15)

Copied from agent-fleet's tracing (fleet #368, #372; infra-bootstrap #443, as told by the kagent session):
- **The helper.** A small `spans` package like fleet's `provisioner/internal/spans`:
  - a child-span helper whose tracer comes from the incoming span (`trace.SpanFromContext(ctx).TracerProvider()`,
    since ukubi-go sets no global provider);
  - `Redact()` on error text before `RecordError`;
  - a recorder that logs one INFO line of per-step milliseconds at the end, so timings show without Tempo and on
    failure.
- **Child spans** where a step can be slow:
  - each land stage (`stages`, `internal/land/hex.go:770`);
  - the space build and the chunk cut (W3);
  - the composer build and each rank (W2);
  - the realm's hello and its land load;
  - chunk and overview serving.

  The 20 Hz tick gets no span; its cost goes into a per-minute timing line.
- **Attributes:** `space.version`, `space.id`, the player's session where there is one.
- **The test:** `tracetest.NewSpanRecorder`, as fleet's `TestCreateWorkerPod_EmitsWarmChildSpans` does.
- **Config, not infra:** `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT=http://platform-alloy.monitoring.svc.cluster.local:4318/v1/traces`
  goes in the game's own `helm/values.yaml` and `helm/realm.yaml` `env:` lists (not a secret; the Alloy network policy
  already admits the game), in the O1 PR.
- **Reading back:** the timing log line first; Tempo by port-forward and `/api/search` when needed.
- **Pitfalls:**
  - an incoming `traceparent` is linked, not parented (public endpoints), so cross-service calls are matched by
    attribute;
  - set the endpoint only once the backend exists;
  - Tempo search lags ingestion.
- **As built (decision O1-a):** spans with no incoming span (the realm's land load, the disc composition) are
  log-only until ukubi-go exposes a root tracer; the realm's egress to Alloy needs infra-bootstrap #450.

## Later

- Quest queries resolved by the realm, pinned to a path and space version.
- Agent-written quests.
- Endless realms as generators.
- The master control room writing the files.

## Order and overlap

The real dependencies (owner, 2026-11-15: phases need not wait on each other unless they must):

| Phase | Needs | Wave |
|---|---|---|
| W1, W2, W3, W6 | nothing (W3 streams today's land; W6's nav uses today's land, as spike S2 did) | A, in parallel |
| W5, T1 | W3 (they rewrite the same page files) | B |
| W4 | W2 (the ranks) | B |
| W7 | W3 (space versions) | B |
| T2 | W3 and T1 | C |
| W8 | replaced by the M lane (Program 2026-11-30) | C |

Each phase is its own PR; the second of two overlapping PRs rebases.

## Program 2026-11-30 · desktop games on a solid foundation

**Why.** The mechanics exist (four classes, combat, mobs, build, the bike, mantle, slide and roll, parties, voice), but
there is nowhere to play for real. Desktop (mouse and keyboard, or a gamepad) gets three action modes; mobile comes
later, leaning turn-based. The realm only clamps client poses today (`physics.Step` has no caller in
`internal/realm`; poses are checked by `ResolveFall`), so honest races and scores need server-stepped movement first.
The owner chose foundation first: no greybox prototype before it.

**The three modes.**
- **Tower Trials** (platformer): scored climbing courses as data; co-op through shared checkpoints; no rope physics.
- **Wave Pit** (co-op hack-and-slash): a party of 2 to 4 in an open-disc zone, no instance; waves, a boss every fifth
  wave, revive.
- **Boulevard Circuit** (bike race): laps with checkpoints, kickers and rails; time trial with ghosts, then live PvP,
  no bike-to-bike collision.

Decisions G-01 to G-24 in `decisions.md` hold the why of each choice below.

### Step 0 · Docs (this page)

`sim-world.md` amended (bet 1, 60 Hz, input replay, kept pieces, ship and interiors, the no-sharding line), this
program, the G rows, `shadow-test.md`. ADR contradictions fixed in the same change: interiors shared against the pose
claim, the ship simulated against the declared leave, and the "two-phone" lines.

### Step 1 · Network probe (no build)

RTT, jitter and loss on today's WebSocket and clock, from two real home networks; 20 Hz melee feel. It sizes the M3
input buffer (3 frames, checked against the p95 jitter) and the snapshot rate. Runs in parallel with M0a.

### M lane · Movement (one lane: every item touches `world-view.ts`)

- **M0a Safety net.** Bits traces (ship, lunge, hop, knock), live-dt feel traces, the phone WASM bench, the WASM byte
  budget raised to about 345 KB (today 324,707 of 330,000 B); dist rebuilt in each PR that grows it. No behaviour
  change.
- **L2 Relief** (prereq of M3). The relief bake (`internal/land/relief.go`, `relief_baked.go`) extends to road and river tiles;
  `Step` reads `hex.Relief`; `Input.Relief` goes; bits-golden relief cases (G-06).
- **M0b Inputs.** Leap, slow and roll become `Input` fields, with a bits case each; `RIDES` deduplicated; empty
  `people` in the predicted `Step`. Re-bless the goldens in one commit.
- **M1 Client split.** `world-realm.ts` splits into transport, remotes (rider and mob interpolation) and feature
  clients. Client only; before M2, since both touch `sendMove`.
- **M2 Phase A.** M2a extracts the mover at the same dt; M2b runs it at 60 Hz with render interpolation behind a flag;
  M2c turns every pose mover into an input producer (G-19), and the desktop scheme of `../04-architecture/desktop-controls.md` (G-22) is built here as the desktop producers. Its first step is a Windows spike on Chrome and Firefox: Alt `preventDefault`, then Sticky Keys on five Shift presses. The ride boost (G-23) is its own item, a rules change that touches the ruleset hash. Still pose claims. Playtest P2: a blind A/B of the feel.
- **M3 Phase B.** M3a: the wire `Input` and a capability bit. M3b: the realm's 60 Hz movement clock inside the 20 Hz
  tick (3 steps per `once()`, counted in ticks), the teststep `advance` at 60 Hz, full rider state in `StateHash`, a
  bench budget for N riders under one lock. M3c: the shadow step, the input buffer with repeat-last, the divergence
  log, client time dilation, the tick history, and the OTLP metrics and alerts (tick and step p99 per instance,
  divergence, correction size, reconciles, underruns, dilation, bytes per player, drains, land load, `Reserve`
  failures, page counters). M3d: `stepTick` and `ackTick`, remote interpolation on server time. The replay golden
  lands in M3.
- **Shadow test** (`shadow-test.md`). Gates M4; W8-lite if it fails.
- **M4 Phase C.** Authority for foot and bike on open land, lenient reconciliation, the combat rules (G-07);
  `ResolveFall`'s check goes.
- **M5 Later.** The ship, interiors and tunnels, each behind a per-space flag.
- **M6 Cleanup.** Delete the claim path, the A/B/C flags and the old-page path; authority spaces refuse old pages.

### F lane · Host and instances (server)

- **F1** `Reserve` at accept plus the inventory snapshot, through one shared `atomic.Pointer` snapshot helper that F4
  reuses. `Reserve` is released on an Append failure (fault test); append-before-apply stays.
- **F2** Decouple realm deploys: compare the built `/app` binary's sha256, pin the golang image by digest, a CI smoke
  against the previous web dist, an update notice in `preStop`.
- **F3** Social out of the realm (G-10, G-11), with the host-owned presence fact. F3a removes the far-list block filter (`delta.go:129`) now; F3b a fake
  host and the ~55 social tests on it; F3c the lock split and the per-session outbox; F3d erasure by pseudonym map
  (G-12), after F1. Backup retention written down.
- **F4** Per-instance step under the one lock: the input queue, the instance epoch, host-routed crossings. F4 owns the
  tick body; M3b and F5 rebase on it.
- **F5** Sim filters and masks (G-09). Needs F4 only; parallel to M3 and M4.
- **F7** Goroutines per instance only on measured contention.
- Capacity: memory and CPU limits from L0 and the M3b bench with 2× headroom (today 50m CPU, 512Mi). Drains capped
  at one old version (G-18).

### L lane · Big land

- **L0** Profile spike: the land build per stage at 1×, 2× and 4×, and one 10× build for time and memory.
- **L1a** Stage `landPath` segments rewritten to village id plus shape-local hex (`internal/land/ranks.go`,
  `internal/stage/stage.go:128` `Find`); proves no persisted id breaks. **L1b** stable decor ids for course anchors:
  reopens W4-f (decor anonymous), an owner call before G4.
- **L3a** A short spec first (store, key, fixture land, cache), then the CI bake checked against the runtime build.
  The bake runs only when its inputs change, cached by input hash; 10× tests and benches nightly; a 1× crop per PR.
  **L3b** The realm and the space server consume the artifact (G-17); `rebuild` and the on-demand pack cut go; after
  F4. **L3c** Nav, the coarse router and spawn placement go chunk-local.
- **L4** Client streaming: a byte-budget LRU with hysteresis, the pyramid for the minimap and strategy, the live layer.
- **L5** Grow the land 10 to 20× (desktop only). Wild-land anchoring for courses before L5.

### G lane · Run layer and games

- **G1a** The tower geometry generator (own PR, law 1).
- **G1** Tower Trials, unscored, on L1a anchors: courses in a new `course.go` (G-14), loaded at start, reloaded on the
  land poll; the course respawn intent (G-16); CI checks anchors exist and the spawn reaches gate 1. Playtest P1: three
  courses with medal times, replayed at least 3 times a session.
- **G2** Wave Pit, unscored, after F5: the wave director in the sim, revive through `downPolicy`, mob knockback on
  riders sized here.
- **G3** The run judge, `run.finished` and boards (G-13), shared checkpoints, the PB ghost (G-15), finish on a draining
  instance (folds W7-b). First on Tower Trials; judges capable participants only. Needs M4, F5 and F3d. Playtest P4:
  the first scored night. Retention: medal times in course files, best wave per party and class, PB and friend-ghost
  delta.
- **G4** Boulevard Circuit: the closed-loop track generator, laps, live PvP. After G3 and L1b. Playtest P5: a live race
  with 4 or more friends, HUD order from the server.

### Critical path

Docs, then the probe in parallel with M0a, then L2, then M0b, then M1 and M2a to M2c (F1, then F3, then F4, beside the M lane),
then M3a to M3d with the replay golden, then the shadow test, then M4 (F5 in parallel), then G3 on Tower Trials (G1
lands earlier on L1a), then G4.

### Out of scope

Mobile (including tap-to-walk routes), anti-cheat for strangers beyond what server-stepped inputs give, rewards,
lobby and countdown UX (decided at build), multi-world services (G-20 keeps the door open), live terrain edits.
