# 32 · Machines as things: mills and forges

Status: decided 2026-12-12 (owner), after two fresh reviews (round 1: 5 blockers, 7 fixes, 4 nits; round 2: 4 fixes, 3 nits; all folded in) and a sync with the visual-language session (the 3D projection sandbox), whose answers are §Shared grammar. Not
built. The build gets its own plan and doubt cycle when it starts.

> **Superseded in part by plan/34 (2026-12-13).** Its "Order on Tinker's side" is replaced by plan/34 A2: v5 lands as
> Tinker's Go core, and the Bun server and its MCP tools retire instead of moving to v5. Its "WorldShape (v4)" is
> stale (`world.ts` is already `v: 5`), and the `projection-vocab` paths are gone from ukubi-game main (Tinker lives in
> its own repo).

Design page (owner-only claude.ai canvas, "Ukubi infra things: kit candidates"):
https://claude.ai/artifact/VgC3yzjFiH2pTR4gkXbF3B. It shows both kits in five states and the link scenes.

## Context

The game draws apps as buildings and reads them through `/api/town` and `/api/town/live`. Machines are drawn
today in two built places, both from earlier plans:

- **plan/17's underside** (built and live): one turtle per Proxmox host and one elephant per VM or LXC under the
  disc.
  - `town/disc.go` builds them from atlas's runs-on edges, and `internal/land` carries them.
  - The client draws them in `cmd/game/websrc/world-under.ts`.
  - `world-chrome.ts` flies the camera there for alerts on hosts, VMs and containers.
  - `ui-strategy.tsx` has an "Underside" chip.
  - `town/mask.go` and `town/public.go` mask the turtles for visitors.
- **plan/13's land lens** (built): the `land` lens in `town-lenses.ts`, with per-host use from `town/lens.go`.

The owner set a different rule in the ideation of 2026-12-12: **everything you can point at is a thing**, nodes
included. Terrain is the stage (the authored land, lore and villages) and carries no data.

## Owner decisions (2026-12-12)

- **Machines are things, not terrain.** The ground never encodes hosts or nodes, and never moves with history.
- **Projection by layer, one kit per kind:**
  - a **Proxmox host is a mill** (a watermill);
  - a **Talos node is a forge** (a smithy), whether it is a VM or bare metal;
  - an **app** keeps the building kit.
- **"Forge" means the Talos node in the world. Forgejo is the Bibliotech** (owner, 2026-12-12): a play on words from
  the French "bibliothèque". It is a proper noun, so it keeps its form in the English UI. It is not the
  conception's Library (episodes, lessons, skills), which keeps that name. The code that uses "forge" for Forgejo is
  renamed in the build (see below).
- **Guests are links, never markers.** A VM or LXC is drawn as the thing its job makes it:
  - a Talos VM is a forge;
  - a service guest is part of its app's building.

  Selecting a mill lights a line to each of its guests' things. Selecting such a thing lights the line back.
  Nothing is drawn on the mill for its guests: no millstones, no count.
- **Bare metal has no mill.** A forge with no line down is bare metal. The source is the explicit list
  `realms.yaml bareMetal`, never a missing edge (see the unknown rule below).
- **The underside stays as lore only.** The turtle and the four elephants stay as world lore, as in the keeper's
  story (`internal/voice/keeper.go`, `persona.go`). They carry no data. The host and guest data, the alert camera
  flight and the strategy chip move to the mills and forges.
- **Dropped kits:**
  - the vessel, which is hard to read as a machine (kept in reserve for storage, where fill is the data);
  - the pack beast, which is not adapted.

## Shared grammar (synced with the visual-language session, 2026-12-12)

The visual language and its engine are named **Tinker** (owner ruling, 2026-12-12); the future shared package
carries that name. Plan 32 is a **skin layer over Tinker**, not a second language. That grammar is ukubi-docs
`design/2026-12-11-visual-language-v0.md`, amended by `design/2026-12-12-visual-language-items-first.md`, with the
sandbox's channel table in ukubi-game `dev/spikes/projection-vocab/channels.ts`.

- **Forms.** A mill, a forge and an app building are each a Thing with a skin. The rule "role = shape" holds. The
  grammar's domains supply labels, icons and skins only; a host's theme words (below) override a label in that
  host only.
- **Conditions map onto the grammar's existing status rows**, with no new rows:
  - offline or not ready: `failed` (hue and ✕);
  - an alert that needs the owner: "your turn" (amber and ▶), which is the LED's "needs you"; any other alert:
    `failed`;
  - pressure: the level itself is magnitude (size or fill). Crossing a threshold gives `pending` (amber and its
    glyph);
  - maintenance or cordoned: a held world state, so a glyph with no status hue. It is a state, not a failure.
- **Levels are size or fill, readable on a still frame.** Motion is for events only and breathing for durations
  only. So fire height and heap size carry load. The mill's wheel turns only when something happens, never as a
  rate.
- **Unknown is a hollow outline with no hue.**
- **Quorum loss is a fact, not staleness.** "API up" switches off, so the quorum mark is `failed`. Everything the
  API would have told you while it is down (node and pod data) is stale: a hatch and an age stamp on the forges and
  pods.
- **Lines.** A solid line is a flow (items move) and a dashed line is a cause. A guest-to-host relation is neither,
  so it is a plain relation line that lights on select.
- **Ids (owner correction: "Esprimos and ryzen are not VM!").** The game and the sandbox's `cluster` and services
  examples share one id shape:
  - a k8s node is `node:<name>`: `node:esprimo-1`, `node:esprimo-2`, `node:ryzen`, `node:talos-gpu-1`;
  - a machine is `host:<name>`: the Proxmox hosts (`host:bnei`, `host:server1`, `host:i9`, `host:ex-laptop`)
    and the bare-metal machines (`host:esprimo-1`, `host:esprimo-2`, `host:ryzen`). Only a Proxmox host is drawn
    as a mill; a bare-metal host is drawn by its node's forge, with no mill;
  - a guest is `vm:<name>` or `ct:<name>`. The GPU node runs on `vm:talos-gpu-1` on `host:i9`;
  - never `vm:` for bare metal.

  A mill, forge or building opens into its circuit (drill-down; see the host interface below).
- **Themes (owner ruling, 2026-12-12):** "The one applying the projection chooses its color, but we should export
  variables for our states for the projector to connect to its own color. Same for behavior and anything we
  export, so we can have a clean interface!"
  - The language exports semantic names only: node states, statuses, unknown and stale, behaviours, link kinds,
    event kinds and item key slots. No colour lives in the engine or the presenter.
  - Each projector supplies a Theme that maps every name to its colour, glyph, shape and label. The sandbox ships an
    Okabe-Ito theme; the game ships a Ukubi-token theme, and plan 32's skins (mill, forge, building) are part of
    the game's projector.
  - Every theme keeps the rule: hue shows status only, always with a glyph, and the theme passes a deuteranopia
    check. For the Ukubi theme, #ec8a72 (danger) against #e3bb7c (warning) is the pair to test.
- **The host interface (owner ruling, 2026-12-12).** Tinker owns the logic. A host such as the game plugs into it
  and never changes the logic. It does so through:
  - **ports** declared on nodes:
    - **in-ports (bindings):** real events drive a state or a source;
    - **out-ports (effects):** a node asks for something outside.

    The host chooses which ports it plugs in, and whether each one is sim or real. An unplugged out-port is
    simulated by the model;
  - the host's **theme** (above). It also holds the host's **words**: a label override per id. Tinker worlds keep
    real ids and plain labels (`ct:forgejo`, "Forgejo"); the game's theme maps them to its own names and looks
    (`ct:forgejo` reads "the Bibliotech"; `host:` Proxmox hosts take the mill skin and `node:` ids the forge skin). In
    the host, its words win over the world's plain label. The same world reads "Forgejo" in the sandbox and "the Bibliotech" in the
    game, and neither side edits the other;
  - **components:** a circuit defined once with parameters (for example a "k8s node"), placed N times, drawn
    collapsed and opened on select.

  This plan's reading, not part of the ruling: a forge would be a placed "k8s node" component and a mill a placed
  "Proxmox host" component, so the game's drill-down opens the component in place (the Ids bullet's drill-down).

  Order on Tinker's side: engine v5 first, then the sandbox's cut-over (its page moves onto the new engine), then
  this interface design (ports, bindings, effects, components, theme with its words), then the package extraction. The game is the first real host, so the
  interface design comes to the game for review before it is extracted.
- **Not settled here:**
  - the shared contract: Tinker's engine v5 is being specified (world state versus item state, six node
    display states). **Code nothing against today's `WorldShape` (v4).** The contract will be the v5 world shape
    plus its event list;
  - the host interface: the shapes of ports, bindings, effects and components are unsettled until Tinker's
    interface design is reviewed by the game. Code nothing against them before that.

## The projection rule

This rule holds for every infra kind, present and future. Each part uses the shared grammar above.

1. **Kind gives the kit.** You know what a thing is before you read a label.
2. **Levels live in the form,** as size or fill, never as a colour or a motion:
   - **mill:** the flour dust is host CPU, the sacks are host memory, the water level is network in. The wheel
     turns only on an event;
   - **forge:** fire height is CPU, the coal heap is memory, the smoke is traffic out.

   Memory is a heap in both kits. A level with no source is drawn at rest, never faked (see the gaps below).
3. **Conditions get one badge,** shown once, the same on every kit and mapped as in §Shared grammar: pressure,
   maintenance (host) or cordoned (node), offline (host) or not ready (node), an alert.
4. **Relations light on select.** Examples: a guest on its host, a node's namespaces, an app on its database.
   Nothing is placed by a relation, so nothing moves (the strategy rule "nothing moves a building" holds).
5. **"Needs you" stays the LED.** The amber marker or LED keeps its one meaning. A failing machine raises it only
   when a card asks the owner to act.
6. **Unknown is never drawn as a fact** (00 R7.1).
   - A node atlas cannot place (in neither `k8sPlacement` nor `bareMetal`) draws as unknown (a hollow outline),
     not as bare metal.
   - When etcd loses quorum the node states freeze: no NotReady mark, no eviction, no scheduling. The quorum mark is
     `failed`, and every forge and pod shows its frame as stale (hatch and age stamp), never as ready. Quorum is 2
     of the 3 control planes, and it falls when a second control plane goes down.

## Today's machines

This table is infra-bootstrap's truth (main, 2026-12-12, after infra #746, #744, #745). It is **not** what atlas
holds today (see the first build step).

| Shown as | What it is | Which (atlas id where one exists) |
|---|---|---|
| Mill | Proxmox host | proxmox (`host:bnei`, .165), server1 (.200), i9 (.213), ex-laptop (.161) |
| Forge with a line to a mill | Talos node, VM | talos-gpu-1 (VM 212 on i9, 20 vCPU, 48 GiB) |
| Forge with no mill | Talos node, bare metal | esprimo-1 (.208), esprimo-2 (.209), ryzen (.215) |
| Part of an app building | Service guest | pg01, pg02, pg-etcd-witness: Postgres (they already have `parent: db:pg-proxmox`) |
| Part of an app building, to be defined | Service guest | forgejo, build-runner, build-runner-laptop: Forgejo. garage-storage: Garage |
| New work | Neither Proxmox nor Talos | Pi 4 (.55): Pi-hole has no graph node and there is no network district yet |

Cases the table leaves out:
- **Retired talos-cp-3** (VM 210 on server1, stopped, destroy pending) is not drawn. Atlas would read it as a
  `vm:` guest of server1 (the `talos_cp_3` resource in infra `terraform/talos-vms.tf`), so build step 1 skips it.
- **PBS runs on the i9 host itself**, not in a guest (`terraform/pbs.tf`). A host-installed service is part of the
  mill, shown in the mill's panel, not as a thing of its own.
- **`ct:forgejo-drill`** is a count-gated throwaway guest (`count = var.forgejo_drill ? 1 : 0`). Atlas reads what
  terraform declares, not what runs, and ignores `count`, so today it is always in the graph. Build step 1 decides:
  skip count-gated resources, or draw the drill always.

## Where the data comes from

The game adds no new feed (the game session's rule). Everything goes through `/api/town/live` and atlas.

**Sources that exist:**
- **Forge levels (CPU, memory):** atlas live `Land.Nodes` (`contract/live.go`, `NodeLand`) gives each k8s node's
  allocatable and per-namespace use. A node's namespaces on select come from the same map. There is no pod-to-node
  edge; plan/17 already said app roots wait for pod placement.
- **Forge not ready:** atlas health for the node.
- **Mill condition:** `contract/live.go` judges a host from the `pve-<host>` blackbox probe first. It then gives
  degraded when "N of M k8s nodes not Ready", or unknown when no k8s node runs on it.
  - Probe down: offline.
  - Degraded only because of its nodes: no badge on the mill. The forge already carries its not ready, and showing
    it twice breaks "each fact once".
  - Unknown: unknown, per rule 6.
- **Guest to host:** atlas has the edge (`EdgeRunsOn` in `internal/extract/machines.go`), and the game already
  reads it in `town/disc.go` and `town/lens.go`.

**Gaps (each is drawn at rest, or with no badge, until a source exists):**
- mill CPU and memory: no PVE host series today. The source (a PVE or node exporter on the hosts) is an infra
  decision for the owner;
- mill water and forge smoke: there is no per-host or per-node network query in `contract/contract.go`;
- pressure, cordoned and host maintenance: no source in `contract.go` or the live frame (for cordoned, a candidate
  is `kube_node_spec_unschedulable`).

## Build steps this plan already knows

1. **Bring atlas's machine graph up to infra main (mountain).** This must come first, because today:
   - `internal/extract/machines.go` reads `terraform/talos/variables.tf` `var.nodes`, which no longer holds the
     nodes. Read `talos/nodes.yaml` instead.
   - `realms/realms.yaml` lacks i9 in `hosts` and ryzen in `bareMetal`. It still places the retired
     talos-cp-3 in `k8sPlacement` and lacks talos-gpu-1 on i9.
   - `cmd/atlas/live.go` fills Ready and `Land.Nodes` only for ids in the graph, so ryzen and the Esprimos get no
     levels today.
   - Give k8s nodes their own `node:<name>` ids and key `Land.Nodes` by them, not by vm id (today the old
     `var.nodes` path keys them as `vm:`). Bare-metal machines become `host:<name>` with no Proxmox role.
   - Take each node's role from `nodes.yaml`. `machines.go` labels every k8s node `control-plane,etcd`, which
     would make the worker talos-gpu-1 a control plane, and the quorum rule needs the real control planes.
   - Skip guests that terraform keeps stopped (`started = false`, talos-cp-3), and settle count-gated guests
     (`ct:forgejo-drill`).
2. **Give Forgejo and Garage a building** that their guests join, with `parent:` rows as Postgres has.
   - Forgejo is `ct:forgejo` (group `delivery`), with the runners in group `build`. Forgejo is also the moon
     `ext:forgejo`, and the build settles which one it is.
   - Garage is `ct:garage-storage` (`data/s3`).
3. **Stop calling Forgejo "forge" in the game.** Ids stay as they are (`ct:forgejo`). What the player reads comes
   from the theme's words ("the Bibliotech"). Code names that say "forge" for Forgejo are renamed too, so "forge"
   means one thing in the code as in the world:
   - the forge PRs and the forge feed (`ui-posts-model.ts`, plan/30's wording);
   - in `realms.yaml probes`, drop the stale `guest-mill: ct:hermesagent` row. `guest-forge` is a live blackbox
     target name (infra `gitops/platform/values/blackbox-exporter/values.yaml`, matched by `joinProbes` in
     `cmd/atlas/live.go`). Rename it only together with infra, or leave it as an internal target name.
   - "mill" clashes too: `realms.yaml` gives the `platform/gpu` group the kit shape `mill`, and
     `internal/yard/archetypes.go` has a "Mill Desk" on `building_watermill`. Give those another shape when the mill
     kit lands.
4. **Move the underside's jobs to the surface,** then strip its data and keep the lore:
   - the alert camera flight in `world-chrome.ts`;
   - the "Underside" chip in `ui-strategy.tsx`;
   - the underside data in `/api/town` (`town/disc.go`, `internal/land`) and `world-under.ts`;
   - the visitor masks in `town/mask.go` and `town/public.go`;
   - the per-host part of the `land` lens.

   plan/29 F6 (the Underside lens does not turn off) goes away with it.

## What changes elsewhere

- **plan/13:** already superseded by 17. Its land lens per host is replaced (build step 4).
- **plan/17:** its underside is replaced by this plan, and the turtle and elephants stay as lore only.
- **plan/18:** its line "Everything else in 17 stands: … the turtles and elephants" and its turtle pins (`UnderOf`'s
  turtle radius, "Go tests pin… the turtles") are superseded in part by this plan.
- **plan/30:** "forge" for Forgejo is renamed (build step 3).
- **Game ownership (ukubi-game, coordinate before touching):**
  - looks and lenses: `town-looks.ts`, `town-lenses.ts`, `world-lenses.ts`;
  - the strategy view: `world-islands.ts`, `world-marks.ts`, `ui-strategy.tsx`, owned by the strategy and fleet
    sessions. Edits wait until ukubi-game #521 and #529 merge;
  - the radial and combat files are owned by game-foundation-work.

## Open for the build plan

- Where mills and forges stand: the Platform village (plan/18 puts the infra cities round the capital) or a
  district of their own.
- Models: KayKit's medieval hexagon pack ships a watermill and a blacksmith. Start from them, or make a custom kit.
- Whether mills and forges carry plan/30's stacks (`world-marks.ts`: open PR, agent at work, needs you).
