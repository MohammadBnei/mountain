# 34: the Tinker Go core and the Tinker hall (a live Tinker world walked in the game)

Status: agreed, 2026-12-13 (an interview with the owner, a doubt cycle, a second interview). Not scheduled: building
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
| A1 | All of Tinker's logic moves to Go: the tick engine (`world.ts`), the view model and why-chains (`present.ts`: `ButtonView`, node and item states), and the corpus layer (`lexicon.ts`, `validate.ts`). It builds to standard Go wasm (`GOOS=js`) for pages and is imported as a native Go module by Go hosts. TypeScript keeps only projectors (`render.ts`, `cardsDom.ts`, the pages). | Owner: "go straight into a go wasm engine", "Everything incl. lexicon". One engine, no work done twice. |
| A2 | The Go engine replaces the planned move of the Bun `server.ts` and its MCP tools to `world.ts` v5 (plan/32's cut-over). This changes plan/32's order: v5 lands as the Go core, not as a TypeScript server. | Owner: "Let's not duplicate the work". The doubt cycle found that `server.ts` runs the old `sim.ts` engine (`server.ts:5-11,130`, `sandbox.ts:7-25`), not v5. |
| A3 | The core is a typed, attributed Graph with its Schema as data: node and edge kinds, edge domain and range, symmetric, acyclic, attributes, status, evidence with a ref. The tick is one interpretation of it, and its marking (items, claims, memory, tick) is kept apart from the structure. A lexical interpretation (vos's word graphs) is another, supplied by the host. Traverse and why are structural walks; the tick's why can also read the event log. | Owner picked option A of the structure-versus-behaviour research (`.wt/research/tinker-structure-vs-behaviour-2026-12-13.md`). Today the engine and the corpus are two type systems, every link kind is defined by its tick rules (`world.ts:932-973`, `validate.ts:319-428`), and `WorldShape` mixes structure and marking (`world.ts:119-137`), so vos's word graphs are refused. Bet: every host link kind can be stated declaratively, and behaviour stays inside the tick interpretation. |
| A4 | Conformance: before the TypeScript logic is deleted, each recorded story in `scenarios/` is replayed by both engines, and the whole state, the events and the view model are compared at every tick, not only the event lines and a few why-lines (today's check). | Doubt cycle: the stories today compare text only (`present.ts:850-903`, `scenarios.test.ts`). |
| A5 | Tinker stays auth-free. It offers a host hook: an allow check per action, so a host decides who may do what. | Library rule: who an actor is and who may act are host concerns. |
| A6 | The pattern is shared with vos, the code is not: vos's static word worlds use the lexical interpretation; the game's live world uses the tick interpretation. A shared card system, if it comes, is host UI and stays out of Tinker. | vos plan (ukubi-docs #56), doubt cycle finding 9. |

## Part B: the Tinker hall (ukubi-game)

| # | Decision | Why |
|---|---|---|
| B1 | Third person, the game's follow camera. No first person (still off the menu, 2026-11-06). | Owner. |
| B2 | Miniature scale: the rider is toy-sized among the diagram's props; props stand house-sized. | Owner. |
| B3 | The game hosts its own implementation of Tinker and imports Tinker's Go core for the logic. The game owns only its side: the projector (props, hall, cards), the host flows (who a player is, sign-in, the allow rule), and the walk on the game's own physics (`internal/physics`), input (`world-input.ts`) and phone rules. No game code goes into Tinker. tinker.bnei.dev gets no walk. | Owner. |
| B4 | A new interior kind, the **tinker hall**, in a town building. It is sized from the world and grows with it, with prop colliders on the floor. The existing code building's "workshop" interior is left as it is. | Owner. Doubt cycle: interiors today are fixed 12x12 rooms with walls only (`world-interior.ts:2,34-35`, `internal/physics/step.go:74-99`), and "workshop" is taken (`town/interior.go:12-13`). |
| B5 | One live world for the whole game, run by the game server on Tinker's Go core; MCP agents act on the same world. | Owner. |
| B6 | Control: everyone is equal (press, switches, build, reset, speed, presets through MCP or the page), except that only the owner may freeze the world. The game enforces this through Tinker's allow hook (A5). | Owner: "Owner can freeze but other than that everyone equal". |
| B7 | Verbs in the hall: walk; E or a tap on a plate or a prop opens the hex radial (plan/31): Press in the centre on a plate, Why as a tile. A press is a write, so it follows plan/31's confirm rule. No building in the hall. | Owner. One pattern everywhere (the radial decision of 2026-12-06). |
| B8 | Looks: game-native props. Each form maps to a game prop; the Kenney kits in `ukubi-kit/kits/` may be used freely. Tinker's theme rules still bind: status owns hue and always comes with a glyph. | Owner. |
| B9 | Layout: the game lays the props on a walkable grid by flow, sources near the door, the flow running deeper into the hall. Every change re-lays the grid: props glide to their new tiles, and players are pushed out of the way. Tinker's force layout is not used here. | Owner. |
| B10 | Overview: the strategy view is extracted into a reusable mechanism, and its first new use is the tinker hall, open to every player there (today it is the owner's page only and never looks into an interior: `world-strategy.ts:1,29-46`). | Owner: "applied first to test here with tinker for all players". |
| B11 | A why answer uses the same card system as vos and Tinker's cards (`cardsDom.ts`), placed by repel forces that keep each card off the camera-to-object ray and off each other, plus an enhanced 3D hologram. | Owner. Overrides "no cards in a 3D world" here. The details need their own ideation (open question 1). |

## Open questions

1. **The why display.** How the cards and the 3D hologram work together; the repel rules (the camera-to-object ray,
   card to card, card to screen edge); what the hologram is. The game's only hologram today is the placeholder box
   shown while models load (`world-holo.ts:1-10`). Ideation with mockups, shared with vos.
2. **The prop map.** Which game prop stands for each form and state, and from which kit.
3. **The Schema's first cut (A3).** The node and edge kinds the tick interpretation needs, stated as data, and how a
   host adds its own.
4. **Delivery.** How the game imports the Go module (the public Forgejo repo: a module path the Go proxy can reach, or
   a vendored tag), and how pages load the wasm.
5. **Freeze.** What a freeze stops (the clock, writes, or both) and how players see it.
6. **Budgets.** Today's server sends the whole world on every tick to every client (`server.ts:132,148-152`); the
   game needs deltas or a view-model stream, a prop budget, and a card cap per device (`cardsDom.ts:35-38`).
7. **Who shows other players in the hall,** and which server relays the world (plan/21 puts shared dynamic state in
   the realm: `21-the-shared-world.md:72`).
8. **The vos link.** The follow-a-link camera (vos plan, decision 8): whether the hall gets it too.

## Slices (proposed, not approved)

A (the tinker repo):
1. The Graph and Schema core in Go, with the tick interpretation, and the full-state conformance harness (A4).
2. present (the view model, why) and the corpus layer in Go, through the harness.
3. Go wasm in the sandbox pages; the TypeScript logic deleted; the allow hook.

B (ukubi-game), after A2:
4. The game server runs the world on the Go core; MCP for agents; the allow rule.
5. The tinker hall: the interior kind, the flow grid, the props, re-layout.
6. The radial on plates and props: Press and Why (a lit path first).
7. The strategy view extracted, applied to the hall for every player.
8. Why cards and the hologram, once open question 1 is settled.
