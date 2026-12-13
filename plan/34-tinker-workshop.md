# 34: the Tinker workshop (a live Tinker world walked in the game)

Status: agreed, 2026-12-13 (interview with the owner). Not scheduled: building starts when the owner says, after the
current lanes.

## Goal

The owner: "can we in tinker make the 3D creation big like ukubi game, so we can walk around seeing the same 'dynamic
diagram' [...] And act like the buttons?" Then: "not fps but tps. Scaling is nice idea, we can see the diagram from a
toy, miniature perspective." And: "Be sure to reuse the game physics and logic, or to enhance both."

So: the rider walks, in third person, through a running Tinker world at miniature scale, presses its buttons and asks
it why.

## Decisions

| # | Decision | Why |
|---|---|---|
| 1 | Third person, the game's follow camera. No first person (still off the menu, 2026-11-06). | Owner. |
| 2 | Miniature scale: the rider is toy-sized among the diagram's props; props stand house-sized. | Owner. |
| 3 | The game hosts its own implementation of Tinker, never Tinker's logic, the same way vos does. Tinker (the public tinker repo) owns the logic: the tick engine, the why-chains, the view state (`ButtonView`, node and item states). The game imports it and owns only its side: the projector (props, hall, cards), the host flows (who a player is, sign-in, the relay), and the walk on the game's own physics (`internal/physics`), input (`world-input.ts`: steer, E) and phone tap rules. No game code goes into Tinker. tinker.bnei.dev gets no walk. vos takes a different layer of Tinker: its static worlds use the corpus/lexicon layer, not the engine; the workshop's world is live, so it uses the engine. | Owner: "Game hosts its implementation of tinker, not the underlying logic (like vos)"; and: reuse the game physics and logic. |
| 4 | It is a building interior: a workshop in town; its door leads into a hall that holds the diagram. Reuses doors, interiors and their colliders. | Owner. |
| 5 | A live world: the same world Tinker's server and its MCP agents act on. An agent builds; the rider walks and presses. | Owner. |
| 6 | One live world for the whole game; every workshop door leads to it. | Owner. Matches `server.ts` (one world). |
| 7 | Engine: Tinker's tick engine is ported to Go, in the tinker repo (a Go module the game imports, as it imports any library), on the TinyGo-wasm pipeline the game physics already uses (native in the game server, wasm in the browser). The port is not a gate: slice 1 runs on Tinker's Bun `server.ts` as an in-cluster service reachable only through the game server. The game swaps to the Go engine once it replays every recorded story in Tinker's `scenarios/` the same way. | Owner asked for a portable Rust engine; on push-back (a third language and a wasm bridge in the Go game server, versus the Go/TinyGo pipeline already proven by the physics) the owner chose Go, walk not gated. |
| 8 | Auth stays host-side: the game server signs players in and relays `/ws` and `/mcp`; Tinker stays auth-free. | Library rule (no host flows in Tinker). |
| 9 | Verbs: walk; press a button (E on desktop, tap on the phone) sends its wish; ask why (E hold, or a hold on the phone) on any prop, item or token. No in-world building. | Owner. `ButtonView` (`present.ts`: wish, armed, turn, why) already carries what a plate needs. |
| 10 | Looks: game-native props. Each form maps to a game prop; the Kenney kits already in `ukubi-kit/kits/` may be used freely. Tinker's theme rules still bind: status owns hue and always comes with a glyph. | Owner. |
| 11 | Layout: the game lays the props on a walkable grid by flow: sources near the door, the flow running deeper into the hall. Tinker's force layout is not used here. | Owner. Reads as a path to walk. |
| 12 | Overview: the game's strategy view, opened inside the workshop, shows the hall from above with the same props. No new toggle. | Owner. |
| 13 | A why answer uses the same card system as vos and Tinker's cards (`cardsDom.ts`), placed by repel forces that keep each card off the camera-to-object ray (and off each other), plus an enhanced 3D hologram. | Owner. The details need their own ideation (open question 1). This overrides the earlier "no cards in a 3D world" rule for this case. |

## Open questions

1. **The why display.** How the cards and the 3D hologram work together; the repel forces' rules (the ray casting from
   the camera to the object, card to card, card to screen edge); what the hologram is. Ideation needed, with mockups.
   It should be shared with vos.
2. **The prop map.** Which game prop stands for each form and state, and from which kit.
3. **A disarmed button.** How the plate shows it, and how its `why` reads.
4. **Grid growth.** How the hall grows when agents add nodes, and what happens to a prop a walker stands next to.
5. **The phone.** Tap on a plate presses; how a hold maps to why, given the phone's tap-only rules.
6. **The Go port.** Its home is the tinker repo (decision 7). Open: its scope (`world.ts` only, or
   `present.ts`'s why-chains too), and when the TypeScript engine retires.
7. **The vos link.** The follow-a-link camera (vos plan 2026-12-13, decision 8): whether the workshop gets it too.

## Slices (proposed, not approved)

1. Tinker `server.ts` deployed in-cluster, reachable only through the game server; the game reads the world.
2. The workshop building and its hall; props on the flow grid; a live tick drawn.
3. Press: plates, E and tap, armed, turn and disarmed.
4. Why: lit path first, then the cards and the hologram once open question 1 is settled.
5. Strategy view inside the workshop.
6. (Parallel) The Go engine port, conformance against `scenarios/`, then the swap.
