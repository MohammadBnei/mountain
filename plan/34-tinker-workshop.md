# 34: the Tinker Go core and the Tinker hall (a live Tinker world walked in the game)

Status: agreed, 2026-12-13 (an interview with the owner, two doubt cycles, each followed by owner answers). Not scheduled: building
starts when the owner says, after the current lanes.

## Goal

The owner: "can we in tinker make the 3D creation big like ukubi game, so we can walk around seeing the same 'dynamic
diagram' [...] And act like the buttons?" Then: "not fps but tps. Scaling is nice idea, we can see the diagram from a
toy, miniature perspective." And: "Be sure to reuse the game physics and logic, or to enhance both." And: "Game hosts
its implementation of tinker, not the underlying logic (like vos)."

So: the rider walks, in third person, at miniature scale, through one live Tinker world. The rider presses its buttons
and asks it why. Building that well needs Tinker's logic as one portable library first, so the plan has two parts: A,
the library (the tinker repo); B, the game's hall (ukubi-game).

## Part A: the Tinker Go core (the tinker repo)

| # | Decision | Why |
|---|---|---|
| A1 | All of Tinker's logic moves to Go: the tick engine (`world.ts`), the view model and why-chains (`present.ts`: `ButtonView`, node and item states), the corpus layer (`lexicon.ts`, `validate.ts`), and an edit API (place, link, remove, load a world) so any host can let people build. Pages run it as wasm built with TinyGo (a bare wasm target, `wasm-opt`, a compact byte wire format, no `encoding/json` across the bridge) under a byte budget fit for phones, the same toolchain as the game's `physics.wasm` (`dev/wasm/build.sh`). Go hosts import it as a native module. TypeScript keeps only Tinker's own projector pages. | Owner: "go straight into a go wasm engine", "Everything incl. lexicon", "TinyGo + budget". A standard `GOOS=js` build measured about 4.2 MB, past the demo's 1 MiB ConfigMap limit. v5 has no edit API today (`world.ts:144-149`: a wish is a press or a switch). |
| A2 | The Go core replaces the planned move of the Bun `server.ts` and its MCP tools to `world.ts` v5 (plan/32's cut-over). The old engine and its live server retire: `server.ts`, `tools.ts`, `sandbox.ts`, `sim.ts`, `model.ts`, `main.ts`, `index.html`. The tinker repo keeps no live server and no MCP: MCP is host code (the game's). Its demo stays static and runs the core as wasm in the page. Slice A1 gives every other file a fate (ported, retired or projector), including `render`, `rules`, `history`, `presets`, `worlds`, `ladder`, `actions`, `layout`, `pending`, `describe`, `marks`, `tokens`, `build`, `cards`, `channels`, `items`, `style` and `theme`. | Owner: "Let's not duplicate the work"; "MCP is host code". The doubt cycle found two engines: `server.ts`, `main.ts` and `render.ts` run on `sim.ts`/`model.ts`/`sandbox.ts`, not v5. |
| A3 | The core is a typed, attributed Graph with its Schema as data, in one Go package: `Node{ID, Kind, Attrs}`; `Edge{Kind, A, B, Trust, Attrs, Evidence}`, with no ID (identity is its kind and ends; a symmetric edge's ends are ordered); `NodeKind{Name, Junction, Attrs}`; `EdgeKind{Name, A, B, Symmetric, Acyclic, MaxIn, Trust, Attrs}`; `Evidence{Kind, Ref, Say}`. `Attrs` is a Go map. `graph.New(schema, nodes, edges)` validates and returns every fault at once; it refuses duplicate edges (a host dedupes before it calls). `Walk` is a breadth-first walk in which a junction node costs nothing; its distance is `Hops`, and `Path` reads a reach's way back. An edge's identity is `s.Key(kind, a, b)`. The wire carries a subset of the schema: edge kinds `{name, symmetric, trust}` and node kinds `{name, junction}`. The Go Schema is the only owner of names: other languages carry them as strings. `trust` (checked or unchecked) is the certainty axis, drawn as a mark and never as a hue; `status` keeps colour. There is no Interpretation type: the tick is a Schema value plus `Step` over a `Marking` (items, claims, memory, tick; `present.ts`'s MARKS become `Flags`) kept apart from the structure, and why reads the event log; a host's own Schema (vos's lexical one) is a value in the host. A node's x and z stay as ordinary attributes: the core ignores them, projectors may read them. The Theme check runs last: coverage and "trust is never a hue" everywhere, colour math only for flat-colour projectors. | Owner picked option A of the structure-versus-behaviour research (ukubi-docs `design/2026-12-13-tinker-structure-vs-behaviour.md`, PR #56), then the vos panel's answers (2026-12-13, ukubi-docs #57): no Interpretation type; x and z stay; the moderator's names and rules; TinyGo and GOPRIVATE stand over the panel's proposals. Today the engine and the corpus are two type systems, every link kind is defined by its tick rules (`world.ts:932-973`, `validate.ts:319-428`), and `WorldShape` mixes structure and marking (`world.ts:119-137`), so vos's word graphs are refused. Bet: every host link kind can be stated declaratively. |
| A4 | Conformance: the Go core exports its state as canonical v5 JSON (`ExportV5(graph, marking)`, sorted keys). Each recorded story in `scenarios/` runs on both engines, and at every tick that export, the events and the view model are compared. The presets, today TypeScript builders (`worlds.ts:16-58`), first become JSON both engines read. The goldens are recorded from TypeScript, run twice, committed, and deleted once the TypeScript logic is gone (plan/16 forbids standing world snapshots). | Doubt cycles: today's stories compare text only (`present.ts:850-903`, `scenarios.test.ts`), and once A3 reshapes the core, only a shared export can be compared. |
| A5 | Tinker stays auth-free. It offers a host hook, an allow check per action, that runs before the engine's own checks. Wish links still hold; the OWNER-only switch rule (`world.ts:490-506`) gives way to B6's actor nodes: everyone switches, only the owner freezes. | Library rule: who an actor is and who may act are host concerns. |
| A6 | vos and the game share the core, never host code. vos's lexical Schema lives in wordsvc (`internal/wordsvc/lexical`), with its own kinds (sense-of, antonym, derives (etymology folded in, with an optional order), hypernym, meronym, related, neighbour, hit; inverse pairs are one directed kind; neighbour edges carry no trust (declared on the kind); junction node kinds: sense, root, step, query), wordsvc dedupes edges before `graph.New`, and its golden test lives in voconsteroid. The game's live world uses the tick Schema and `Step`. Cards: `cardsDom.ts` stays Tinker's own projector for its pages; a host builds its own cards on the same pattern and imports no TypeScript from Tinker. | vos plan (ukubi-docs #56); the vos panel's answers (ukubi-docs #57); owner, 2026-12-13; doubt cycles. |
| A7 | The Go module is fetched from the public Forgejo repo (`git.bnei.dev/MohammadBnei/tinker`) with plain `go get` and `GOPRIVATE=git.bnei.dev`, which only keeps proxy.golang.org and sum.golang.org out of the fetch. No credentials, no LAN reach. No GitHub mirror. | Owner, 2026-12-13: "self hosting should be fluid and easy, not full of read tokens and scopes". The game's `Dockerfile:11-12` today expects every module on proxy.golang.org: that note changes. |

## Part B: the Tinker hall (ukubi-game)

| # | Decision | Why |
|---|---|---|
| B1 | Third person, the game's follow camera. No first person (still off the menu, 2026-11-06). | Owner. |
| B2 | Miniature scale: the rider is toy-sized among the diagram's props; props stand house-sized. | Owner. |
| B3 | The game hosts its own implementation of Tinker and imports Tinker's Go core for the logic. The game owns only its side: the projector (props, hall, cards), the host flows (who a player is, sign-in, the allow rule), and the walk on the game's own physics (`internal/physics`), input (`world-input.ts`) and phone rules. No game code goes into Tinker. tinker.bnei.dev gets no walk. | Owner. |
| B4 | A new interior kind, the **tinker hall**, in a town building. It is sized from the world and grows with it, with prop colliders on the floor. The existing workshop interior (`game/atlastree.go:15`) is left as it is. This needs physics work: interiors today are walkable boxes only (`internal/physics/step.go:74-99`), passed to wasm in fixed slots (`internal/physwasm/bridge.go:552-554`), with about 11 KB of `physics.wasm` budget left. | Owner. Doubt cycles: interiors are fixed 12x12 rooms (`world-interior.ts:31-32`). |
| B5 | One live world for the whole game, run by the realm on Tinker's Go core; MCP agents act on the same world. | Owner. |
| B6 | Control: players, and MCP agents, are actor nodes in the Tinker world, so its own wish links name who may press. Everyone acts the same way (press, switch, build through MCP, reset, presets), except that only the owner may freeze the world. The game's allow hook (A5) maps a signed-in player or agent to its node. | Owner: "Owner can freeze but other than that everyone equal"; "Players as world nodes". |
| B7 | Verbs in the hall: walk; E or a tap on a plate or a prop opens the hex radial (plan/31): Press on the hub of a plate, Why as a tile. A press is a write: hub press, then the confirm ring and its timer, then the act. Plan/31 gains this transition (today its hub is not a tile). On the phone, a tap on a plate out of reach selects it, a second tap walks there (mobile-controls). No building in the hall. | Owner. One pattern everywhere (the radial decision of 2026-12-06). |
| B8 | Looks: game-native props. Each form maps to a game prop; the Kenney kits in `ukubi-kit/kits/` may be used freely. Tinker's theme rules still bind: status owns hue and always comes with a glyph. | Owner. |
| B9 | Layout: the game lays the props on a walkable grid by flow, sources near the door, the flow running deeper into the hall. Every change re-lays the grid: props glide to their new tiles, and players are pushed out of the way. Tinker's force layout is not used here. | Owner. |
| B10 | Overview: the strategy view is extracted into a reusable mechanism (its camera rig, its overview pass, its plate pick); the bell, the faces and the feed stay owner-only. Its first new use is the tinker hall, open to every player there. Today it is the owner's page only, in the owner-only bundle, and never looks into an interior (`world-strategy.ts:1,29-46`). The extracted part must fit `chunk-world.js`'s 56,000 B budget. | Owner: "applied first to test here with tinker for all players". |
| B11 | A why answer uses the same card pattern as vos and Tinker's cards (`cardsDom.ts`), built in the game (A6), placed by repel forces that keep each card off the camera-to-object ray and off each other, plus an enhanced 3D hologram. | Owner. Overrides "no cards in a 3D world" here. The details need their own ideation (open question 1). |

## Open questions

1. **The why display.** How the cards and the 3D hologram work together; the repel rules (the camera-to-object ray,
   card to card, card to screen edge); what the hologram is. The game's only hologram today is the placeholder box
   shown while models load (`world-holo.ts:1-10`). Ideation with mockups, shared with vos.
2. **The prop map.** Which game prop stands for each form and state, and from which kit.
3. **The tick Schema's first cut (A3).** Settled 2026-12-13 (owner): one node kind per behaviour (thing, source,
   state, queue, button, any, all, clock, count, wait) and the edge kinds flow, cause and wish, so link domains are
   schema data. The bet holds for kinds and domains only: the other v5 rules (attr types and ranges, attrs that name nodes,
   rules across edges, scope) stay Go code in `tick.Check`, the owner's pick. Declaration order, which v5's results
   depend on, is an `ord` attr. Tinker CI builds TinyGo from slice 2 as a build check that reports the size (about
   218 KB at v0.2.0, measured with the CI job's build); slice 4 sets the budget. Slice 2 shipped as tinker v0.2.0.
4. **Freeze.** Settled 2026-12-13: a freeze stops the clock and every write (press, switch, edit, reset, load); reads
   (`tinker_look`, which also answers why and history) keep working, so why answers do not drift. A write is refused at the host door ("the world is
   frozen"), not logged by Step. Only the owner freezes, over the owner's realm socket (`TinkerOp{freeze}`, gated by the
   ticket role), never over MCP. Watchers get a `frozen` flag; slice 6 draws it as a glyph and a word, never a hue
   alone (B8).
5. **Budgets.** Wasm: settled in slice 4. World stream, settled 2026-12-13: whole-view frames (`AppendView` JSON), sent
   only when the bytes changed and only to watching pages, at most about 8 KB a second each (measured on v0.5.0: 1.8 to
   7.8 KB raw per view). The host drops ButtonViews of other actors before sending, so actor nodes do not inflate it.
   Revisit deltas past 32 KB raw. Prop and card budgets belong to slices 6 and 9.
6. **Player nodes (B6).** Settled 2026-12-13: a node is made lazily at the first press or switch and kept (a remove is
   an ordinary edit). Ids are `p-<pseudonym>` and `a-<agent name>`, never the OIDC subject; the owner maps to
   `tick.Owner`. A new actor gets copies of the wish links of the presets' existing `you` node (the template; owner
   pick). Guests get no node and no stream. Agents sign in to MCP with one shared bearer, `UKUBI_REALM_MCP_TOKEN`, and are
   named by the MCP client name (sanitised to `[a-z0-9-]{1,24}`) (owner picks).
7. **The re-layout push (B9).** Who moves a player when the grid re-lays: plan/21 has the server only clamp the
   client's pose.
8. **Which server holds the world.** Settled 2026-12-13 (owner pick): the realm. It already has identity, the
   socket, presence (interiors are shared instances, so players in the hall see each other with no new code) and the
   event log. Plan/21's "ids, never meaning" is amended: a Tinker world is public game content, visible to every
   signed-in friend, and MCP tool descriptions say so. The world's shape, freeze and live marking persist: the marking is
   saved at graceful shutdown and restored, and the event log is compacted (last claim per node and key, last departure
   per subject), never trimmed by age, so why stays true across a redeploy.
9. **Plan/32's rest.** Its ports, bindings, effects and components: whether they land in the Go core, and when.
10. **The vos link.** The follow-a-link camera (vos plan, decision 8): whether the hall gets it too.

## Slices (proposed, not approved)

A (the tinker repo):
1. The Graph and Schema core in Go (A3): `graph.New` with its faults, `Walk` and `Path`, trust and evidence on edges, natural
   keys, canonical JSON. Acceptance: a toy, non-lexical schema covering a junction, a symmetric kind, an acyclic kind,
   MaxIn and a refused duplicate edge, green in Tinker CI, and a version tag. This is what vos waits for (ukubi-docs #56). The file-fate table
   (A2).
2. The tick Schema, `Step` and its marking, the edit API, `ExportV5`, the presets as JSON, the conformance harness
   (A4).
3. present (the view model, why) and the corpus layer in Go, through the harness. Shipped as tinker v0.3.0 (owner
   picks, 2026-12-13): the harness keeps one hash of the view per tick, not full goldens; the theme rules (coverage,
   status always with a glyph, trust never a hue) have their Go owner in `tick/present/theme`, the colour math stays
   TypeScript; Flags are three badge names a host hands in when it draws, and where they are stored is decided in
   slice 5. `describe.ts` has no runtime caller and retires in slice 4, unported.
4. TinyGo wasm in the sandbox pages under its budget; the TypeScript logic and the old engine deleted; the allow hook;
   the static demo on wasm.
   Shipped as tinker v0.4.0 (2026-12-13), with the owner's picks: the page runs on the wasm (a gzip budget of 200,000
   bytes, CI rebuilds the committed wasm and fails on any difference); `model.ts` is folded into `render.ts`;
   `cards.ts` and `cardsDom.ts` stay, and on desktop the why lines hang in a card titled by what it explains, clear
   of the panels and of its anchor (the phone keeps its bottom sheet); A5's hook is `Allow(Wish)`, run first for
   each wish in `Step`; edits get no hook, and a freeze is the host's rule, with no engine code. After the goldens were
   deleted, the story files carry their own events, why lines, a few pinned view fields and a few final marking
   fields. The tinker repo had turned private on Forgejo; it is public again (owner, 2026-12-13), so A7 needs no
   credentials (`go list -m -versions` lists v0.1.0 to v0.5.0 anonymously). tinker.bnei.dev moves to gitops in
   infra-bootstrap, following pi-lab.

B (ukubi-game), after slice 4 (waits on nothing beyond this plan's decisions):
5. The realm runs the world on the Go core; MCP for the owner's Claude Code and fleet agents; player and agent nodes;
   the allow hook. Edits cap labels at 64 chars (control characters stripped), the world at about 300 nodes and 600
   edges, `tinker_load` at 64 KB, with a per-token edit limit; MCP text is framed as world data, not instructions.
   Reset and load events record their actor. Compaction runs on overflow, at about 100k events. An edit on a live
   world fails with "reset first (this wipes the run for everyone)". First boot is an empty world: the owner runs
   `tinker_load` and the result persists (so no `--tinker-world` flag and no presets PR). Four PRs, in order:
   1. ukubi-game `internal/tinkerhost`: the world owner (pure: Act, Step, Edit, Freeze, View, Why, Export), actors and
      allow, log compaction, the module fetch (go.mod, Dockerfile, CI `GOPRIVATE`).
   2. ukubi-game realm wiring and MCP: a 1 Hz ticker off the realm lock (lock order r.mu, then world.mu), proto
      `TinkerOp`/`TinkerView`, watchers, the `tinker.world` event and the save at shutdown; `POST /mcp` on the realm
      listener (one shared bearer, tools `tinker_look {since_tick}` (history folded in), `tinker_why`, press, switch, place, link, remove, reset, load; no freeze tool).
   3. agent-fleet: the credential-proxy allowlist for `realm.bnei.dev` (`definitions/load.go:56` `serviceHosts`; the refusing check is :529) and
      agent egress to it.
   4. infra-bootstrap (owner merges): secret `UKUBI_REALM_MCP_TOKEN` in `ukubi-realm-config`.
   Acceptance, deployed: `tinker_look` from the owner's Claude Code shows a loaded world ticking; a fleet agent presses
   and places on two-key-door or cluster plus `you`; the owner freezes over the socket and an agent cannot; the world
   survives a realm redeploy with its why answers intact; two tabs sending `TinkerOp{watch}` both receive views.
6. The tinker hall (after open questions 2 and 7): the interior kind, the physics for floor colliders and a live resize, the flow grid, the props,
   re-layout and the push.
7. The radial on plates and props: Press and Why (a lit path first); plan/31's hub transition.
8. The strategy view extracted, applied to the hall for every player.
9. Why cards and the hologram, once open question 1 is settled.
