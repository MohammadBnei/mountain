# 32 · Machines as things: mills and forges

Status: decided 2026-12-12 (owner). Not built. The build gets its own plan and doubt cycle when it starts.

Design page (owner-only claude.ai canvas, "Ukubi infra things: kit candidates"):
https://claude.ai/artifact/VgC3yzjFiH2pTR4gkXbF3B. It shows both kits in five states and the link scenes.

## Context

The game draws apps as buildings and reads them through `/api/town` and `/api/town/live`. It has no projection
for the machines under them, such as Proxmox hosts, Talos nodes, VMs and LXCs. Earlier plans gave two answers, and
neither was built:

- plan/13: hardware is never a building; the hosts are a land lens that recolours the ground;
- plan/17: one turtle per Proxmox host and one elephant per VM or LXC under the disc.

The owner set a different rule in the ideation of 2026-12-12: **everything you can point at is a thing**, nodes
included. Terrain is the stage (the authored land, lore and villages) and carries no data.

## Owner decisions (2026-12-12)

- **Machines are things, not terrain.** The ground never encodes hosts or nodes, and never moves with history.
- **Projection by layer, one kit per kind:**
  - a **Proxmox host is a mill** (a watermill);
  - a **Talos node is a forge** (a smithy), whether it is a VM or bare metal;
  - an **app** keeps the building kit.
- **Guests are links, never markers.** A VM or LXC is drawn as the thing its job makes it:
  - a Talos VM is a forge;
  - a service guest is part of its app's building (pg01, pg02 and pg-etcd-witness are part of Postgres;
    forgejo and the build runners are part of Forgejo; garage-storage is part of Garage).

  Selecting a mill lights a line to each of its guests' things. Selecting such a thing lights the line back.
  Nothing is drawn on the mill for its guests: no millstones, no count.
- **Bare metal has no mill.** A forge with no line down is bare metal, so the missing link is the fact.
- **Dropped kits:**
  - the vessel, which is hard to read as a machine (kept in reserve for storage, where fill is the data);
  - the pack beast, which is not adapted.

## The projection rule

This rule holds for every infra kind, present and future.

1. **Kind gives the kit.** You know what a thing is before you read a label.
2. **Levels live in the form.** Continuous values drive the shape, never a colour:
   - **mill:** wheel speed is host CPU, the sacks are host memory, the water is network in;
   - **forge:** fire height is CPU, the coal heap is memory, the smoke is traffic out.

   Memory is a heap in both kits.
3. **Conditions get one badge.** A discrete condition is one badge with a glyph, a word and a status hue, shown
   once. The badges are the same on every kit:
   - pressure;
   - maintenance (host) or cordoned (node);
   - offline (host) or not ready (node);
   - an alert.
4. **Relations light on select.** Examples: a guest on its host, a pod on its node, an app on its database.
   Nothing is placed by a relation, so nothing moves (the strategy rule "nothing moves a building" holds).
5. **"Needs you" stays the LED.** The amber marker or LED keeps its one meaning. A failing machine raises it only
   when a card asks the owner to act.

## Today's machines (infra-bootstrap main, 2026-12-12, after infra #746)

| Shown as | What it is | Which |
|---|---|---|
| Mill | Proxmox host | proxmox (.165), server1 (.200), i9 (.213), ex-laptop (.161) |
| Forge with a line to a mill | Talos node, VM | talos-gpu-1 (VM 212 on i9) |
| Forge with no mill | Talos node, bare metal | esprimo-1 (.208), esprimo-2 (.209), ryzen (.215) |
| Grey forge with a dashed line | Retired Talos VM, stopped | talos-cp-3 (VM 210 on server1), until it is destroyed |
| Part of an app building | Service guest | pg01, pg02, pg-etcd-witness: Postgres. forgejo, build-runner, build-runner-laptop: Forgejo. garage-storage: Garage |
| App building | A machine that is neither Proxmox nor Talos | Pi 4 (.55): Pi-hole, in the network district |

## Where the data comes from

The game adds no new feed (the game session's rule). Everything goes through `/api/town/live` and atlas.

- **Forge levels:** atlas live `Land.Nodes` (`contract/live.go`, `NodeLand`) gives each k8s node's allocatable
  and per-namespace use. Its health and `Event.Node` give the conditions.
- **Mill condition:** blackbox already probes each PVE host's `pveproxy:8006` (infra-bootstrap CLAUDE.md,
  Observability), which gives online or offline.
- **Mill levels (gap):** there is no host CPU or memory series for the PVE hosts today. The build plan decides
  the source, for example a PVE or node exporter on the hosts. That is an infra change, so the owner decides it.
  Until then a mill draws its condition only, with the wheel at rest, and never a fake level.
- **Guest to host (check in the build):** plan/17 said atlas has the VM/CT to host edge. The build plan confirms
  it, and confirms how a guest resolves to its thing (a k8s node name for Talos VMs; the app's building for
  service guests).

## What changes elsewhere

- **plan/13:** already superseded by 17. Its rules "everything is a building except the hardware" and "the land
  lens" are void for machines.
- **plan/17:** its underside (one turtle per Proxmox host, one elephant per VM or LXC, a sagging disc) is replaced
  by this plan. Hosts and nodes stand on the surface as mills and forges. A building's root to its machine
  becomes a line that lights on select.
- **Game ownership (ukubi-game, coordinate before touching):**
  - looks and lenses: `town-looks.ts`, `world-lenses.ts`;
  - the strategy view: `world-islands.ts`, `world-marks.ts`, `ui-strategy.tsx`, owned by the strategy and
    fleet sessions;
  - the radial and combat files are owned by game-foundation-work.

## Open for the build plan

- Where mills and forges stand: the Platform village (plan/18 puts the infra cities round the capital) or a
  district of their own.
- Models: KayKit's medieval hexagon pack ships a watermill and a blacksmith. Start from them, or make a custom kit.
- How the conditions map from atlas health (down, degraded, unknown) to the badges. Unknown is never drawn as down
  (00 R7.1).
