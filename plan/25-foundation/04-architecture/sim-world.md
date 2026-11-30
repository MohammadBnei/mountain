# ADR: sim-world, one Go core for the world and everything that moves on it

Status: proposed 2026-11-15, after an architect round and one doubt round (`../05-doubt/sim-world.md`). The owner said
yes to writing it; approval is pending the reviewed page. Amended 2026-11-30 by the desktop games program
(`../06-roadmap/sim-world-build.md`, rows G-01 to G-21 in `../06-roadmap/decisions.md`): a baked land artifact
replaces the build in the realm, movement steps at a fixed 60 Hz, input replay is full W8 with lenient
reconciliation, player-built pieces stay, and ship and interiors join authority later.

## Context

The MVP is done. The goal now is a world stable enough to build on with trust and speed. The pain is growth.
- **The world will grow:** the disc about 2× in radius (`DiscR` 54.66, `town/disc.go:35`), plus many spaces linked by
  portals: building interiors, the underside, sky and space, dungeons, and later endless procedural realms.
- **Every space is shared and realm-authoritative**, for explore and strategy alike.
- **Load:** 20 to 50 players in a busy space, up to about 30 spaces live, 20 Hz, a result final within about 150 ms.
- **Changes land on the next reload.** The lore is not written yet; the owner will move things, rarely.
- **No solo mode.** When no server is up, the laptop runs the realm (owner, review comment).
- **Procedural generation is next.** If it proves efficient and interesting it spreads to more parts, so the
  file-to-map contract must carry it from day one.

What stands in the way today:
- The realm holds one `World` (`internal/realm/land.go:18`) behind one pointer, one lock and one land hash. A client
  whose land hash differs is refused at hello ("another land: reload the page", `internal/realm/realm.go:529`), so a
  land change makes every reconnect fail until the page reloads.
- The layout is history-dependent state: villages and lots are logged as `layout.stepped` events
  (`game/layout.go:12-19`) and each new layout is stepped from the last (`LayOut`, `town/village.go:792`). The log is
  the source of truth, so the same graph can give two towns; the stepper itself is not the problem.
- Most land stages are whole-world passes: massifs, pits, tunnels, caves, roads, lairs, the guild hall and village
  placement (doubt finding F3). Chunk-local generation is not possible for them as written.
- Bit-exactness is claimed, not proven: `math.Exp` (FMA-gated assembly) and `math.Hypot` (assembly) take architecture
  paths on amd64 that pure Go and WASM do not. `town/`, `internal/combat` and the realm (`place.go`, `fight.go`,
  `build.go`, ...) use `math.Sin/Cos/Atan2` outside the lint, and no test compares the gc and WASM builds bit for bit.
- Movement is a pose claim checked by `World.ResolveFall` (defined `realm.go:886`, called on each move at `:700`). The
  client steps at a variable dt; the ship's flight model lives only in TS (`world-ship.ts`, Go has only its hull
  collision, `physics.ShipLand`), and the lunge and auto-hop live outside `Step`.
- Snapshots are full protojson every tick: every body to every page, mobs already filtered per cell
  (`realm.go:421-429`).
- Interiors and the underside are private: the page sends no pose there (`world.ts`, plan/20 T4).
- Combat and mobs live in `internal/realm` with Postgres and sockets, mixed with transport.

## Decision

**A bounded space is generated whole, baked per land version as a CI artifact, and shipped as pinned,
content-addressed chunks. One pure Go sim
package runs every mover in the realm; the page runs its `Step` to predict its own mover.**

- **The authored layer.** Spaces, portals, zones, regions, placements (villages, lots, the hall, massif and lair sites)
  and generator parameters are versioned files in git, reviewed by PR, pinned by commit sha. Atlas projects them like
  any other repo. A placement changes only when the owner edits it; a new graph node gets a default slot written as a
  proposal, and nothing placed ever moves on its own. Placement becomes a generator behind the contract below: the new,
  enhanced placement system turns the graph into proposed placements, with today's stepper as its first pure version.
  Its output becomes a reviewed file, never a logged event. The `layout.stepped` log, the old district layout and the town page retire. The master control room comes later and writes these files.
- **The world model.** A space is a pure function of (pinned files, graph snapshot, seed, generator version). The graph
  snapshot is pinned in git as a bake input (the Pins panel PR, W2-b). CI builds it whole once per land version
  (amended 2026-11-30, G-01) and cuts it into chunks: the existing binary `WriteHex` form (`internal/land/wire.go`), one file per
  chunk, cached forever. Chunk ids are per space version (whole-space stages touch every chunk; `placement.md` F12). The client streams chunks and no longer builds
  land. Decor node ids become (chunk, index) (open: L1b; course anchors use village id plus shape-local hex, G-14).
- **Spaces in the realm.** One instance per (space, version), each stepping its own state (one realm lock, W7-a), loaded
  while someone is in it or strategy watches it. A new version starts a new instance; the old one drains. The welcome
  names the version; a portal admits to a version the page holds or can fetch. Interiors and the underside become
  shared instances with their own colliders; their movement stays a pose claim checked against their boxes until their
  space's authority flag turns on (amended 2026-11-30, G-05).
- **The placement contract.** What a placer reads, how positions are written, and how the page projects looks:
  `placement.md` (a composed stage by strength, origin-blind paths and queries, a style spec, build-time laws).
- **Strategy on the whole world.** The realm instance holds the whole space, so strategy is simulated on the full
  world. The page gets one small overview per (space, version), content-addressed and cached forever: hex graph,
  low-res height and biome, zones, placements, portals. Full chunks stream only where the camera zooms in. Long orders
  walk the hex graph. At map zoom, snapshots carry units grouped per hex or region; single bodies only in the zoomed
  area.
- **The sim core.** A pure `sim` package: movement (`Step`), fight and mobs, pulled out of `internal/realm`. The realm
  builds all of it; the WASM builds only `Step` for prediction. Its ABI is `step(state, inputs) → state` over plain structs. Mover profiles (rider,
  ship, mob, boss, resident, critter, animal, carrier) share one two-level nav: chunk or hex graph first, the 0.5-unit
  grid only near the mover, replans only when the goal moves a cell.
- **Who the realm simulates.** Reactive movers: players, mobs, bosses, an agent that walks to you; ships once the ship joins authority (until then a
  ship flight is a declared leave, G-05). Residents,
  critters and carriers stay scripted from the shared clock (already the same on every page) until one needs to react.
- **Movement by input replay.** Movement steps at a fixed 60 Hz in the realm and the page (snapshots stay 20 Hz, the
  page interpolates its render). The client sends tick-stamped inputs; the realm steps them in tick order; the client
  predicts and corrects only on a real divergence beyond a tolerance (lenient reconciliation: the player wins in
  normal play). The realm keeps a tick history for lag compensation. `ResolveFall`'s pose check goes last, after a
  replay golden. First scope: foot and bike on open land; the ship and interiors join behind a per-space flag
  (amended 2026-11-30, G-03 to G-05).
- **Bit-exact, proven.** Exp and Hypot join `internal/ptrig`; the lint bans every `math` function with assembly; `town/`
  and every generator join the exact set; a CI test runs the same inputs through gc and the TinyGo WASM and compares
  `Float64bits`.
- **Snapshots.** Binary protobuf, quantized positions, deltas, interest filtering for bodies as for mobs.
- **No solo mode.** plan/21's solo fallback ends; the laptop runs the realm when no server is up.
- **Kept state.** Inventory and progression stay realm events in its Postgres (plan/21). Player-built pieces stay
  (amended 2026-11-30: the code and the instances decision keep them). Mobs and bosses reset like dungeons. Operations, threads and rooms live in atlas, fleet and operations.
- **Language.** Go. The cost is path replans (81 to 426 µs against a ~4 µs `Step`), not the language; the pure ABI
  keeps a later port contained.

## Order

1. **Proof of determinism:** Exp, Hypot, the wider lint, the gc-against-WASM golden.
2. **The placement stage and the server-built land** (now CI-baked, G-01): the composer, the laws and the first slice of `placement.md`
   (massifs and roads as generators, the stepper reading pins instead of the log);
   `WriteHex` chunks and the strategy overview by content id, the client
   streams instead of building. The town page and old layout retire.
3. **The `sim` package:** fight and mobs extracted; the ship, lunge and auto-hop in `Step`.
4. **Spaces:** one realm instance per (space, version), shared interiors and underside, binary delta snapshots, strategy
   interest by zoom.
5. **Input replay:** the M lane of `../06-roadmap/sim-world-build.md`: a fixed 60 Hz step, tick-stamped inputs,
   shadow stepping, then authority per space. The shadow test (`../06-roadmap/shadow-test.md`, two desktops on
   separate real networks) gates authority; it replaces the two-phone test.
6. **Later:** endless realms as another generator behind the same contract; the master control room writes the files.

## Alternatives considered

| Option | Why not |
|---|---|
| A: whole world per space, built in the client | 2× radius is 4× area: today's 775 ms startup task becomes ~3 s on desktop, 9 to 12 s on a phone |
| B: small bounded spaces only | No large continent; a portal pause everywhere |
| C: every chunk generated locally | Most land stages are global (F3); endless realms come as another generator behind the contract |
| D: sharded sim processes | Ops cost with no need at 20 to 50 players. Worlds reached by ship are mid-term separate services; snapshots crossing the seams are serialisable values so that split stays open (G-20) |
| E: thin client, no WASM sim | Loses prediction: every move waits a round trip, bad for racing and PvP |
| A Rust engine | Language is not the bottleneck; one Go code for realm and WASM is already bit-exact |
| Lore as atlas rows | Breaks atlas's rule that projections rebuild from repos; no dev persistence, review or revert |

## Consequences

- Growth is a file edit and a reload; nothing moves unless the owner moves it.
- The client stops building land, which removes the 775 ms startup task and the phone's 3 to 4× of it.
- The realm becomes many instances; plan/21's single world and single hash end.
- The lunge and auto-hop already step in Go; the ship's `StepShip` joins authority later. The TS movement copies are
  deleted only after their bits traces match (M0a).
- Residents stay cheap; making one reactive is a profile change, not a new system.

## The bets

1. ~~Building a bounded space whole on the server stays affordable.~~ Broken for a 10 to 20× land: `land.Build` goes
   from 166 ms to about 1.7 s at 4× hexes (`07-spikes/s2-nav.md`). Amended 2026-11-30 (G-01): the land is baked as a
   CI artifact per land version and the realm loads it; the realm keeps the whole land resident in flat arrays. The
   page's render geometry is built per chunk as it streams in.
2. 60 Hz input replay with lenient reconciliation feels right for racing and PvP. The shadow test
   (`../06-roadmap/shadow-test.md`) settles it before authority; W8-lite is the fallback.

## Not doing

- Endless procedural realms in this foundation (the contract is ready for them).
- Solo mode: the laptop runs the realm instead.
- Realm-simulated residents, critters and carriers before one needs to react.
- A Rust port.
- Live rebuild of a space mid-session.
- Sharding spaces across processes (worlds reached by ship are separate services, mid-term).
