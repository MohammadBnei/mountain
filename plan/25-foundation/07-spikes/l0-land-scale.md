# L0 land scale: where the build breaks at 10x

> Status: spike record (2026-11-30). Measure only; nothing shipped.

Branch `spike/l0-profile` (ukubi-game, commit 21cbb364, pushed so the code is visible; no PR). Machine: Apple M1 Pro, 16 GB, go 1.27.4, native (not WASM). Tool: `cmd/l0prof`, one process per run, median of 3 runs. Peak heap is `HeapInuse` sampled every 3 ms; resident is `/usr/bin/time -l` maximum RSS.

## Question

Decision G-01 (`../06-roadmap/decisions.md`): one continuous land, 10 to 20x today's, baked per land version. Before L3a, which stage of the build does not scale, and how big are the baked artifact and the resident land?

## How the land's size scales

- `land.BuildCtx` (`internal/land/land.go:848`; `Build` at `:836` wraps it) takes a `Disc`. `Disc.R` is the radius, `Disc.Zones` are radius bands, `Disc.At` is each building's place. `scaleDisc` and `snapDisc` fit it to the hexes.
- Hexes follow the area: about 11,000 hexes at 1x, 109,000 at 10x. Chunks are 8 by 8 hexes (`chunkN`, `read.go:21`).
- There is no `town/disc.go` in this repo any more. The disc is data: the dense fixture `cmd/game/websrc/world-land.dense.json` (76 buildings, 35 supply roads, `r` 54.66).
- Spike S2 built its "2x disc" by doubling the radius (so 4x the hexes) and tiling four turned copies of the buildings. `internal/space/bench_test.go` keeps that as `doubled()`.
- L0 does the same for any area multiple k: radius and every place times sqrt(k), k copies of the buildings turned 360/k degrees, zones scaled. Density stays the same. Villages stay as served, because their hex lists cannot be scaled; l0prof passes no placed buildings (the fixture has none), the same setup as `doubled()`, so placed-building cost is not in these numbers.
- So S2's "4x hexes, 1.7 s" is k = 4 here, and it measures 1.27 s on this run.

| Area | Hexes | Chunks | Decor items | Houses | Halls |
|---|---|---|---|---|---|
| 1x | 11,053 | 194 | 13,462 | 76 | 27 |
| 2x | 21,967 | 386 | 26,844 | 152 | 54 |
| 4x | 43,777 | 736 | 53,296 | 304 | 108 |
| 10x | 109,063 | 1,788 | 132,320 | 760 | 270 |

## Build, per stage (ms, median of 3)

| Stage | 1x | 2x | 4x | 10x | 10x / 1x |
|---|---|---|---|---|---|
| snapDisc + landOf (spec) | 0.6 | 0.9 | 1.5 | 3.5 | 6 |
| cells | 0.9 | 2.3 | 5.9 | 12.5 | 14 |
| water or level | 11.7 | 30.7 | 97 | 480 | 41 |
| roads | 0.5 | 2.7 | 6.9 | 25 | 50 |
| coast | 1.7 | 3.5 | 7.4 | 22 | 13 |
| terraces | 15.0 | 30.6 | 93 | 452 | 30 |
| wilds, props, passes, pins | 2.2 | 3.6 | 7.0 | 19 | 9 |
| massifs | 18.3 | 41.7 | 108 | 493 | 27 |
| pits | 25.7 | 67.4 | 169 | 875 | 34 |
| tunnels (halls and bores) | 33.8 | 146 | 593 | 4,920 | 146 |
| caves, features, drops | 2.3 | 3.9 | 7.4 | 20 | 9 |
| plots (landOfBuild) | 6.9 | 26.9 | 102 | 611 | 89 |
| spirals, chunk sort | 1.4 | 2.5 | 5.2 | 11.5 | 8 |
| decor and chunks | 6.4 | 16.4 | 46 | 173 | 27 |
| relief decode | 0.1 | 0.1 | 0.1 | 0.1 | 1 |
| **`land.Build` total** | **128** | **381** | **1,273** | **8,457** | **66** |

Hexes grow 9.9x from 1x to 10x. A linear build would take about 1.3 s at 10x. It takes 8.5 s. One 10x run in the first batch took 7.4 s and one in a later run 13.8 s: the spread is GC (6.3 GB allocated at 10x against 0.33 GB at 1x, 19x for 10x the hexes).

## After the build (ms, median of 3)

| Step | 1x | 2x | 4x | 10x |
|---|---|---|---|---|
| space.Cut (chunks, base, overview, ids) | 2.7 | 5.0 | 9.5 | 24 |
| gzip of every body (best, serial) | 146 | 246 | 424 | 997 |
| space.Pack | 0.6 | 1.0 | 1.8 | 4.2 |
| gzip of the pack | 154 | 298 | 573 | 1,523 |
| law 2 nav graph, jumps (`BuildNav`) | 20 | 43 | 86 | 239 |
| nav graph, walk-only | 19 | 42 | 83 | 230 |
| nav graph, coarse (rider's level) | 6.2 | 14.8 | 31.9 | 101 |
| `CheckReach` (rebuilds the jump graph; the walk graph only for on-foot targets, none here) | 22 | 43 | 87 | 237 |
| BFS from spawn on the built graph | 0.2 | 0.5 | 1.4 | 2.7 |

Law 2 holds on every size: 113, 218, 428 and 1,048 land targets (`LandTargets`; the realm's lair targets are not included), none unreachable.

## Memory

| | 1x | 2x | 4x | 10x |
|---|---|---|---|---|
| Peak heap during build, MB | 9 | 16 | 28 | 62 |
| Peak heap, whole run (build, cut, gzip, nav), MB | 15 | 25 | 47 | 127 |
| Peak resident, whole run, MB | 36 | 45 | 70 | 149 |
| Heap the built `HexLand` keeps, MB | 2.4 | 4.5 | 8.6 | 20.5 |
| Heap the jump nav graph keeps, MB | 1.5 | 3.0 | 5.9 | 14.9 |

Memory is linear in hexes. The kept land is about 190 bytes a hex today (a `*Hex` with strings, a map index, decor slices). Nothing here is a memory problem at 10x; time is.

## The non-linear stages

Three stages are quadratic. They are the same bug in three shapes: a linear scan over a list that grows with the land, run once per hex.

1. **tunnels (4.9 s of 8.5 s at 10x, 146x for 9.9x hexes).** `stageTunnels` (`tunnel.go:80`):
   - `borePath` (`tunnel.go:233`) is a breadth-first flood through every land hex between two halls, on a `map[cell]cell`. It floods the whole disc-shaped area out to the target, not a corridor. Bores grow with k and so does their length (the land grows by sqrt(k)), so the work grows with k squared. It runs again when the pits bent the way (`tunnel.go:164`). The CPU profile at 10x puts 1.38 s of 3.2 s of sampled build time here, plus the map traffic.
   - The halls loop walks every kept pit cell for every hall (`tunnel.go:126`): halls times pit cells.
   - `padCell` (`tunnel.go:98`) scans all pads for each hall and each bore.
2. **`padGap` and `gapOf` per hex.**
   - `padGap` (`hex.go:635`) loops every pad. It is called for every hex in `massifBlocked` (`massif.go:165`), for every hex in `plotsOf` (`hex.go:741`, 94% of that stage's CPU) and for field hexes (`hex.go:805`).
   - `pitBlocked` (`pit.go:21`) calls `massifBlocked` again for each pit kind, so the whole scan repeats per kind.
   - `gapOf` (`land.go:794`) loops every pad and water segment per hex; `heightOn` calls it, and `stageWaterOrLevel` calls `heightOn` twice per hex (`hex.go:260`). Profile: 85% of that stage.
   - Pads grow with k and hexes grow with k, so this is k squared too. It accounts for massifs (27x), pits (34x), plots (89x) and water or level (41x).
3. **terraces (30x) and decor and chunks (27x).** Mild. The profile shows map and slice growth (`growslice`, `mapaccess2_fast64`), not a scan: allocation and GC pressure on a big `map[cell]*Hex` build. No code path found beyond that; counted as GC-bound, not quadratic.

Everything else is within 9x to 14x for 9.9x the hexes (cells, coast, roads, nav, cut).

The gzip steps are serial and linear (about 1 s and 1.5 s at 10x). Not a problem for a CI bake; they parallelise per body.

## What a baked land weighs

Measured with the current wire (`space.Cut`, `space.Pack`, gzip best):

| | 1x | 2x | 4x | 10x |
|---|---|---|---|---|
| Chunk bodies, raw | 1.17 MB | 2.27 MB | 4.51 MB | 11.4 MB |
| Chunk bodies, gzip | 0.33 MB | 0.63 MB | 1.24 MB | 3.10 MB |
| Pack (base and all chunks), gzip | 0.28 MB | 0.54 MB | 1.05 MB | 2.62 MB |
| Overview body, raw (gzip) | 24 (8) kB | 39 (12) kB | 70 (19) kB | 163 (40) kB |
| Index JSON, raw | 47 kB | 92 kB | 179 kB | 439 kB |

Linear, about 1.05 MB raw and 0.28 MB gzip per 10k hexes. The overview is one cell per chunk: it is the minimap's data, a coarse pyramid level already.

Estimates, not measured:

- **LOD pyramid.** Three bytes a hex (level, kind, decor density) is 0.33 MB at 10x; the levels above it add a third. About 0.45 MB raw, 0.1 MB gzip. The minimap is the top level (the overview, 163 kB, is level 1 of it).
- **Nav component graph.** A `u16` component id per walkable hex is 0.22 MB raw, about 30 kB gzip after run-length. The component edges (stairs, bores, ramps, cave mouths: 270 halls, about 1,000 connectors at 10x) are some 30 kB. The `NavGraph` itself is not shipped: it is 15 MB resident and 240 ms to rebuild.
- **Whole artifact at 10x:** about 3.3 MB over the wire (3.1 chunks, 0.1 pyramid, 0.05 nav, index as is; the index wants a binary form, 440 kB of JSON is 250 bytes a chunk). About 12 MB raw. At 20x, double it.

## The realm's resident land in flat arrays (estimate)

Per hex, flat: level `i8`, kind `u8`, turn `u8`, mask `u8`, model `u16`, feature `u8`, drop `f32`: 11 bytes. Add nav arrays (`nb` 6 x `i32`, xz 2 x `f32`, jump and double-jump bits, floor flags: about 40 bytes) and a decor index (4 bytes a hex plus 4 a item). Per item: 6 `f32` (24 bytes).

At 10x (109k hexes, 132k items):

| Part | MB |
|---|---|
| Hex arrays (11 B x 109k) | 1.2 |
| Decor items (24 B x 132k) | 3.2 |
| Decor index | 1.0 |
| Nav arrays (40 B x 109k) | 4.4 |
| Component ids, pyramid | 0.7 |
| Spec lists (pads, halls, bores, plots, finds) | 0.5 |
| **Total** | **about 11** |

Against about 35 MB today (kept land 20.5 plus nav 14.9). At 20x: about 22 MB. Either is small beside the realm's tick state. Resident memory is not the constraint on a 4 server cluster.

## Not measured

- WASM speed. S2 found it several times slower than native; the page must not build.
- The load path: decoding a baked pack into flat arrays. Estimated cheap (it is the wire the page already reads), but unmeasured.
- Villages at scale: their hex lists are fixed, so a real 10x layout may move decor and plots counts.
- Rivers and coast shape at 10x: the disc is a scaled copy, so the rivers (`rivers` stage 0 ms) are as served.
- `terraces` and `decor and chunks` GC share: a run with `GOGC=400` would show it.

## Recommendation for L3a

Bake in CI, load at runtime, never build in the realm or the page. Even unfixed, 8.5 s is fine for a CI bake. The problem is authoring and the fast preview path, and 20x would be 30 s or more because of the squares.

1. **Fix the three scans first (small, mechanical, before L3a).**
   - A uniform grid over pads (and water segments), one lookup a hex, built once per `prep`. It replaces `padGap` and `gapOf`. Build `massifBlocked` once per build and reuse it across pit kinds.
   - `padCell` becomes a map. The halls loop reads `keep` through the hall's own ring, not every kept cell.
   - `borePath` becomes A* on a flat array over the bounding box of the two halls, not a map flood over the disc.
   - Expected: linear stages only, about 1.5 s at 10x (estimate: the 1x column times 10, plus the small stages). Law: build time grows no faster than hexes; pin it with a benchmark at 1x and 4x in CI.
2. **Bake per land version in CI.** The artifact is, in one content-addressed set:
   - the chunk pack as today (3.1 MB gzip at 10x), index in a binary form;
   - the LOD pyramid: three levels over the overview, the minimap at the top;
   - the nav component ids and component edges, plus the law 2 verdict (so the realm and the page never run `CheckReach`).
   Gzip the bodies in parallel.
3. **Keep at runtime** (realm and page):
   - the near chunks, streamed by distance as the startup stream does;
   - the nav component ids, in flat arrays, resident for the whole land (about 11 MB);
   - the stepping physics' `Relief` and the decor collider index, per chunk, built on chunk load;
   - the fine rider route (`Router.Route`), the fine window only; its coarse graph (`newCoarse`, `physics/coarse.go:51`, built with `BuildNav`: 101 ms at 10x) stays, its arrays baked and loaded into the flat nav arrays above.
4. **Drop from the runtime:** the fine `NavGraph` (15 MB, 240 ms) and `CheckReach`; `BuildNav` runs at runtime only for the coarse graph, from baked arrays (rec. 3). **Proposal: amends W6-e.** Law 2 moves from the realm's land build to the CI bake: a bake that fails it ships nothing, and the realm keeps the last good baked version. It needs a new `decisions.md` row (L3-a) when L3a is built.
5. **Fast preview path** for authoring: build at 1x or 2x (about 0.4 s) on the same code. The 1x land is a valid slice of the big one only if it uses the same seed and scaling; check that in L3a.

## Open questions

- Is the 10x target one disc (what this measured) or a disc plus separate lands joined by gates? A disc has one `padGap` problem; separate lands do not.
- Do villages' hex lists get generated per village (so they scale), or stay hand-placed? This changes the decor and plot counts at scale.
- Should the pyramid's decor level hold impostors for far trees, or only density? Density is the 0.45 MB above; impostors are an extra bake.
