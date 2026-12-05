# 31 · The radial system: a honeycomb, one machine, one item API

Status: approved by the owner's answers, plus the plan defaults in section 2a, 2026-12-05 (interview, then answers to the
open questions). The design was doubted by a fresh reviewer and the findings are folded in. This plan amends plan/23's
"two-ring radials" line: a drill in place is not a second ring.

Precedence: plan/31 wins for the radial over plan/23 and plan/24 until R10 amends them.

Paths are under `ukubi-game/cmd/game/websrc/` unless stated.

## 1. Context

The radial becomes the game-wide interaction system. Today it has four item shapes, no icons, no groups and no confirm.
Items past the eighth are dropped without a word, and six places build their items on their own. The first honeycomb
attempt was rejected on look. The owner picked the **honeycomb** mockup instead.

Scope: world acts, the Menu, the strategy map, combat and abilities, build and social, and many of the H menu's items.

## 2. Owner decisions

**Look.**
- Six flat-top hex tiles round a dark centre hex. Each tile is an icon over a label.
- The lit tile has an accent fill, a white edge and a glow. A shut tile is greyed, with its reason on a second line.
- A notch on the hub points at the pick. The hub names the pick and gives a one-line hint. The world dims behind.
- On a phone the honeycomb sits at the screen's centre with big tiles.

**Shape.**
- Six slots per level, at most two levels. A group drills in place: the hub shows a breadcrumb ("World › Map"), and one slot
  becomes a Back tile.
- One exception, `SAFETY_REPORT`: Safety… › Report… › reason has three levels, and it is the rider's alone.
- Empty slots are outlines. Context suggestions fill every one of them, at any level.

**Opening works both ways everywhere.**
- A click or tap opens the radial as a menu. A hold-flick-release picks in one gesture. The world never pauses.
- **Drill is release, then pick.** Releasing on a group opens it as a menu, drilled in place with Back and the breadcrumb.
  A second click or flick picks the child. There is no dwell-drill and no pause-to-drill timer.
- **Combat draws at the press.** An ability key draws the honeycomb at once and freezes the camera while held. A flick lights
  a spell and the release casts it. Moving, jumping and dodging keep working. A still release casts the current spell.
- **E draws at the press too, in a fight and out of one.** A release with no flick is E's still rule (section 2a).
- **Phone slot buttons** draw at once on every touch. A quick tap still casts, and the brief flash is accepted.

**Back and confirm.**
- Esc, the pad's B and the right button go back one level. At the top level they close.
- **Confirm is a 0.6 s hold,** as in Destiny 2. A write fills a ring on its tile while the press is held. Releasing early
  cancels. It is the same for Block and for every write, including a suggested one.
- **The confirm rule is "serious acts plus PvP"** (owner decision). Only an act that reaches other people, the fleet or the
  registry and cannot be undone with the same gesture confirms: start, stop, errand, the decision answers, Answer ask, and
  later Block, the Report reasons, Invite and merge-type acts. PvP confirms too: turning the flag on or off, and attacking
  another player. Ordinary game acts never confirm: pick, drop, throw, plant, chop, mine, gather, engage, attacking a mob,
  spells.

**H.** An H tap, or the Menu button, opens the group honeycomb (Me, Social, World, System) as a menu. The tab strip lives only
inside People, Settings and the Map panel.

**Strategy.**
- The sidebars go. A click on a building or a district opens its honeycomb, projected onto the map. A picked tile opens a card
  by the building. The card grows to a side panel, then to full size.
- "Needs you" and the Feed move to a **bell** at the top right, **in strategy and in explore**. One mixed list, with what needs
  the owner pinned on top in amber.

**Suggestions.** Every empty slot at any level. Each carries a spark, and a write still confirms through the hold. They are
resolved once per opening.

**Rollout.** Live, step by step, with no flag. Each PR is coherent on its own: no two face pickers at once, and no feature
left unreachable.

**Architecture.** One typed state machine (states, events, guarded transitions, effects as data, no ad-hoc flags) and one
declarative item API. The limits are enforced in one place, and every place is configuration.

**Kept from today:** `sectorOf`, `Track.v`, `yawOfStick`, the avatar facing ("the character looks where I point") and the
sector tick.

## 2a. Plan defaults (the owner may override)

The owner did not decide these. The plan chose them, and each can change without touching the rest.

- **Hold-flick-release onto a write tile does not run.** Only the 0.6 s press runs a write. A flick and release leaves a menu
  with the tile lit.
- **E's still rule.** E is a `still: 'primary'` opener: a release with no flick runs E's default act, so a tap still picks up
  and talks (section 4.5). The box, pad and click openers stay menus on a still release.
- **Enter or A held confirms** a write, like the 0.6 s press.
- **A click on a write tile says "Hold to confirm"** and does nothing else.
- **Every write needs the hold, and only a write:** the serious acts and PvP above (fleet Start and Stop, the decision answers, Block, Report and Invite, the PvP flag, attacking a player). A game act never does.
- **The card is about 380 by 300 px** (section 7.2).
- **Back takes the drilled group's own slot.** It came from review, not from the owner.
- **The explore bell's choices.** A bell row with no building opens its card anchored under the bell, in explore as well as in
  strategy. A row with a building opens strategy and flies to it.
- **Who sees the bell:** the owner only. Visitors and signed-out players get none, because needs are the owner's. It polls
  only while the owner's page is open.

## 3. Today's code

| Piece | Where | Fate |
|---|---|---|
| Geometry helpers (MAX_ITEMS, DEAD_PX, sectorOf, nearOf, layout, Track) | `world-radial.ts` | kept; the hex versions replace nearOf, layout and rxFor |
| `makeRadial` | `world-radial.ts` | already tree-shaken from the bundle; deleted with its test rewritten (saves 0 bytes) |
| The live radial's module state, the handle, the view | `ui-radial.tsx` | module state replaced by machine state; the handle stays as the seam; the view is redrawn |
| Item sources | `ui-actions.ts` (FOCUS_ROWS, GLOBAL_ROWS, KEY_ROWS), `ui-cues.ts`, `ui-focus-box.tsx`, `world-kit.ts`, `world-rider-menu.ts` | one place per kind (section 5.4) |
| Store gates | `ui-contracts.ts` (RADIAL_KINDS, Overlay), `ui-chart.ts` (`overlay()`, `settle()`) | gain the strategy kinds |
| Router | `world-router.ts` (the `overlay` context, `ContextDeps.radial`) | Esc and B go back; moves pass in combat |
| Strategy | `ui-strategy.tsx`, `ui-strategy-feed.ts`, `ui-wide.ts`, `ui-faces.tsx`, `world-keep.ts` | section 7 |

The camera already holds still while a radial is open, for the mouse and the pad (`world-view.ts`).

## 4. The state machine: `ui-radial-machine.ts`

A pure reducer, `step(state, event) -> { state, effects }`, in the shape of `ui-chart.ts`: a refused event returns the same
state and no effects. It reads no page, no clock and no store. The executor in `ui-radial.tsx` runs the effects.

### 4.1 State

```ts
export type RState =
  | { phase: 'closed' }
  | {
      phase: 'open';
      kind: RadialKind;
      tree: Tree;                 // resolved once at open; the reducer drills without calling back
      path: readonly string[];    // [] top, [group], or [safety, report] (SAFETY_REPORT only)
      track: Track;               // origin, centre, n, moved, hi, held, touch; v = the summed vector
      byKey: boolean;             // focus returns to the opener
      faces: boolean;             // the place turns the avatar
      passMoves: boolean;         // the router lets movement through while held (combat)
      still: 'menu' | 'primary';  // the opener's rule: a release that never moved stays a menu, or runs the place's primary
      arm: { slot: number; token: number } | null;   // a confirm hold in progress (section 4.5)
    };
```

There are no module flags for the keyboard opener, the pointer lock, the next focus or the boxes. The pointer lock is read
live on each event and passed in. The facing restore stays in the executor's world binding, because it reads the world's
turn counter.

### 4.2 Events

| Event | From |
|---|---|
| `open {kind, tree, at, centre, held, input, byKey, faces, passMoves, still, lit?}` | a place's opener |
| `move {x, y, centre}`, or under the pointer lock `move {dx, dy, centre}` | the capture-phase pointermove. `centre` is read from the pin's drawn position at that moment. Locked, the reducer sums dx and dy into `track.v`, clamped to the ring |
| `stick {x, y}` | the pad's right stick |
| `step {by}` | arrows, Tab |
| `release` | the hold's key, button or thumb lifted |
| `pick {slot?}` | a click or tap on a tile, Enter, Space, A |
| `press {slot?}` / `lift` | a press began or ended on a write tile (the confirm hold) |
| `hold {at}` | the opener's key or button pressed again inside an open menu: a flick and release picks. The re-hold event, in place of a `press` with no slot; its release never runs the opener's primary |
| `back {why, locked}` | Esc, B, the right button, the Back tile, the hub's back chevron. `locked` is read at the event |
| `close {told}` | a press outside, the Menu key again, the store closed or refused it |
| `drop` | the hold lost (blur, the box's cancel, the pad lost) |
| `timer {id: 'confirm', token}` | the 0.6 s confirm timer fired |

### 4.3 Effects

```ts
export type Effect =
  | { t: 'overlay'; to: Overlay }                 // store.send; a refusal becomes close {told: false}
  | { t: 'run'; key: string }                     // the executor re-checks the leaf's `when`, then runs it or says why
  | { t: 'primary' }                              // a still release of a `still: 'primary'` place
  | { t: 'say'; words: string }                   // a shut tile's reason
  | { t: 'tick' }
  | { t: 'face'; v: readonly [number, number] }   // faces and held
  | { t: 'faceBack' }
  | { t: 'focus'; to: number | 'opener' | 'canvas' }
  | { t: 'timer'; id: 'confirm'; token: number; ms: number }   // ms is CONFIRM_MS = 600
  | { t: 'ring'; slot: number | null }            // the confirm ring on a tile (view)
  | { t: 'listen'; on: boolean };
```

### 4.4 Transitions

Guards: **runnable** (the top level holds a leaf or group that is neither shut nor suggested), **shut** (the tile has a
reason), **write** (the leaf has `confirm`), **top** (`path` is empty), **escLocked** (`why === 'esc'`, held and locked).

| From | Event | Guard | To | Effects |
|---|---|---|---|---|
| closed | open | not runnable | closed | none (the opener's fallback runs) |
| closed | open, not held | runnable | open as a menu, lit = `lit` or the first runnable | overlay, listen on, focus |
| closed | open, held | runnable | open, held, nothing lit | overlay, listen on |
| open | move, stick | past the dead zone, the lit tile changes | lit = the tile (an empty sector lights nothing) | tick, face (faces and held), focus (not held) |
| open | step | | not held, lit = next | focus, tick |
| open | release | not held | unchanged | none |
| open | release | lit leaf, not shut, not write | closed | listen off, overlay none, focus, faceBack, run |
| open | release | lit write leaf | open as a menu, the tile stays lit | focus (a hold-flick never confirms; the 0.6 s press does; a plan default, section 2a) |
| open | release | lit shut | open as a menu | say |
| open | release | lit group | path + group, not held, lit = its first child | tick, focus |
| open | release | lit back | as `back` | |
| open | release | nothing lit, not moved, `still: primary` | closed | listen off, overlay none, faceBack, primary |
| open | release | nothing lit, not moved or touch | open as a menu, lit = first runnable | focus |
| open | release | nothing lit, moved, top | closed | listen off, overlay none, focus, faceBack |
| open | pick | leaf, not shut, not write | closed | the same as release on a leaf, run |
| open | pick | write leaf | unchanged | say "Hold to confirm" (a plan default) |
| open | pick | shut | unchanged | say |
| open | pick | group | path + group, lit = first child | tick, focus |
| open | pick | back | as `back` | |
| open | pick | empty | unchanged | none |
| open | press | write leaf, not shut | arm = {slot, token + 1} | ring slot, timer confirm |
| open | press, no slot | not held, drilled | held = true, nothing lit | none (a flick then lights, and the release picks) |
| open | back, close, drop, release | arm set | arm = null, then the row's own transition | ring none, before the row's other effects |
| open | lift | arm set | arm = null | ring none |
| open | move, stick | arm set, the lit tile changes | arm = null | ring none |
| open | timer confirm | token = arm.token | closed | listen off, overlay none, faceBack, run |
| open | timer confirm | token differs | unchanged | none (a stale timer) |
| closed | timer confirm | | closed | none |
| open | back | escLocked | unchanged | none (Esc under the lock is the browser's) |
| open | back | not top | path pops, not held, lit = the slot of the group left, arm = null | ring none, tick, focus |
| open | back | top | closed | listen off, overlay none, focus, faceBack |
| any | drop | held | closed | listen off, overlay none, faceBack |
| any | close {told} | | closed | listen off, overlay none if told, focus, faceBack |

**Invariants**, checked after every step of every scripted test:
- a level has exactly 6 tiles;
- `path.length` is at most 1, except under `SAFETY_REPORT`, where it is at most 2;
- a shut, empty or back tile never emits `run`;
- a write leaf emits `run` only from a confirm timer;
- each opening emits `overlay none` exactly once;
- `run` and `primary` are always the last effect, after `faceBack`.

**Stale tiles.** The tree is resolved once, at open. If a tile went stale before it runs (Block's answer arrived, the ride
changed), the executor re-checks the leaf's `when` at run time and says the reason instead of running it. There is no refresh
event.

### 4.5 Gestures and confirm

| Gesture | Mapping |
|---|---|
| Click-open: the box's dots, the Menu button, an H tap, a building click, a tap on one's own rider | `open` as a menu. Blender's pie menu does the same: a quick press and release leaves it open |
| Hold-flick-release: the pad's Y, the box, an H hold | `open` held at the hold timer (400 ms, today's); `move` lights, `release` picks. As GTA V, Red Dead Redemption 2 and The Witcher 3 |
| E and combat: ability keys 1 and 2, the pad's X and LB, the dock's slot buttons | `open` held **on the press**, with `faces`. Ability places have `still: 'primary'` (cast) and `passMoves`. E's opener has `still: 'primary'` too; its primary is today's E tap act, taken through the focus's primary action (the first act of the focused kind's FOCUS_ROWS, the one a tap on E runs today). The camera holds. `SLOT_HOLD_MS` and the slots' tap-and-hold split go |
| Drill | a pick, or a release, on a group. No timer |
| Back | the Back tile, the hub's chevron, Esc, B, the right button |
| Confirm | a press on a write tile arms a 0.6 s hold with a filling ring. The timer firing runs it; lifting early cancels. By keyboard or pad, Enter or A held does the same (a plan default). Destiny 2 confirms this way |
| Reduced motion | view only: no scale, no fade, no glow pulse; the ring fill steps instead of animating; a drill swaps tiles with no slide |
| Phone | the anchor is forced to the centre; the ring is smaller; the thumb lights the tile under it; a lift off every tile keeps a menu; a drill is a tap |
| Touch flash | a slot button draws at once on every touch; a quick tap still casts, and the brief flash is accepted |

A hold-opened release with no flick follows the opener's `still`: `'primary'` (E, the slots) runs the primary, so a tap on E still
picks up and talks; any other opener, a box hold included, stays a menu.

### 4.6 Router changes (`world-router.ts`)

- **Keys** (the `overlay` context). Today every key the radial and the Menu key do not take is swallowed. When
  `radial.passMoves()` holds (a held radial of a combat place), keys bound to forward, left, back, right, jump, roll, crouch
  and sprint pass to the `view` context. Every other key is still swallowed. Esc is `back`, no longer `close`.
- **Pad.** B is `back`. While `passMoves`, the jump, roll and sprint presses pass through, and A picks only while the radial
  is a menu. The left stick is read by the view, so moving already works.
- **Right button.** A right press maps to `back` while a radial is open, under the lock or not.
- **Seam.** `ContextDeps.radial` gains `passMoves(): boolean` and `back(): void`.
- **Tests.** The router rows "Esc closes" and "B closes" become "goes back". A new row asserts that movement keys, jump and
  roll pass through under a held ability radial.

### 4.7 The hub's text

Each of the hub's two lines shows the first item that applies.

- Line 1: the lit write tile's `confirm` question, then the lit tile's label, then the breadcrumb.
- Line 2: the lit tile's shut reason, then "Suggested · why", then the lit tile's hint, then "Back" when drilled and nothing
  is lit.

At 320 px the ring shrinks and the hub drops under 48 px. Line 2 then goes: a shut reason stays on its tile, and a hint is
dropped. Hands-on QA runs at 320, 360 and 390 px and on desktop.

### 4.8 Tests: `ui-radial-machine.test.ts`

- One row per transition in section 4.4.
- Scripts: click then pick; hold, flick, release; hold, flick to a group, release (a menu at level 2), pick the child; slot
  press then a still release gives `primary`; slot press, flick, release gives `run`; a write held 0.6 s runs, and released at
  0.5 s does not; a stale confirm token is ignored; Back from level 2 and from the top; escLocked.
- The invariants, after every step. Geometry stays in `world-radial.test.ts`.

## 5. The item API: `ui-radial-items.ts`

### 5.1 Types

```ts
// who opened it: E, a slot's key, the focus box's hold, the pad's Y, H, a click
export type Opener = 'e' | 'slot' | 'box' | 'pad' | 'h' | 'click';
// e.g. focus: held { e: 'press', box: { ms: 400 }, pad: { ms: 400 }, click: null }, still { e: 'primary' };
// a box hold released with no flick stays a menu
export const SLOTS = 6, CONFIRM_MS = 600;
// a group never sits inside a group, except Safety, then Report, then a reason, the rider's alone
export const SAFETY_REPORT = { place: 'rider', path: ['safety', 'report'] } as const;

export type Avail = boolean | string;             // true runs; false hidden (its slot left to a suggestion); a string is shut, with the reason
export type Effect3 = 'nav' | 'self' | 'play' | 'write';
// nav opens a view; self changes only this player; play is a game act (pick, chop, engage, a spell), never confirmed;
// write is a serious act or PvP, and the only class that confirms. Confirm is derived from the class, never declared
type Of<C, T> = T | ((c: C) => T);

// a leaf over the registry: label, when, why, run and roles are the ActionDef's; the place adds an icon, a hint and a group
export interface Ref { act: string; icon?: IconName; hint?: string }
// a leaf no registry row holds: the rider's (MenuDeps), a slot's spells, strategy's face picks
export interface Own<C> {
  id: string; label: Of<C, string>; icon?: IconName; hint?: Of<C, string>;
  when?(c: C): Avail; run(c: C): void; effect: Effect3; on?(c: C): boolean;
}
export type Leaf<C> = Ref | Own<C>;
export interface Group<C> { id: string; label: string; icon?: IconName; hint?: string; when?(c: C): Avail; children: readonly (Leaf<C> | Group<C>)[] }
export type Item<C> = Leaf<C> | Group<C>;

export type Anchor = { at: 'centre' } | { at: 'world'; id: string };   // building id or town:<civ>

export interface Place<C> {
  kind: RadialKind;
  title: Of<C, string>;
  items: readonly Item<C>[];                   // slot = index; stable
  anchor: Of<C, Anchor>;
  held: Partial<Record<Opener, { ms: number } | 'press' | null>>;   // per opener: the hold timer, 'press' (combat and E), or null for click only
  still?: Partial<Record<Opener, 'menu' | 'primary'>>;             // a property of the opener; default 'menu'
  primary?(c: C): void;                        // required when any opener has still = 'primary'
  faces?: boolean;
  passMoves?: boolean;
  suggest?(c: C, path: readonly string[]): readonly Leaf<C>[];   // path = the level shown: [] top, [group] drilled
}
export function definePlace<C>(p: Place<C>): Place<C>;   // throws
export function resolve<C>(p: Place<C>, c: C, actions: readonly ActionDef[], extra?: readonly Leaf<C>[]): Resolved;   // warns and drops
```

- **Confirm is derived, not declared.** Every leaf whose effect is `write` confirms with the 0.6 s hold. A `Ref` takes its
  effect from the ActionDef. There is no per-item confirm switch, so no write can skip it. A suggested write confirms the same
  way.
- **ActionDef gains `effect: Effect3`,** classified once in R1. Realm social asks, Block, Report, Invite, PvP, fleet Start and
  Stop and the decision answers are `write` (every registry write takes the hold, a plan default). Ride, Ready, mute, the mic and slot assignment are `self`. Panels, faces and the
  map are `nav`.
- **Icons** are optional until R3. R3 makes `icon` required on `Own` and `Group`; a `Ref` takes the ActionDef's `icon`, which
  R3 adds to the focus and global rows.

### 5.2 Limits, one place

`definePlace` **throws** on:
- a level with more than 6 items, or a group with more than 5 children;
- a group inside a group, except at `SAFETY_REPORT`;
- a duplicate id in the tree, or the id `back`;
- an empty group;
- a `Ref` whose `act` is not in the registry (a place built with refs is defined at boot, after the registry);
- an opener with `still: 'primary'` and no `primary`.

`resolve` **never throws.** A dynamic overflow (an adapter that cast too many items) warns once and drops the excess. It
always returns 6 tiles per level.

**The `SAFETY_REPORT` exception** is one named constant. Nothing else gets depth 3, and the machine's invariant reads the same
constant.

**Contract test** `ui-radial-places.contract.test.ts`: every place, resolved against every HUD fixture state, gives 6 tiles per
level and the Back tile in the drilled group's slot; ids are unique; every FocusKind has at most 6 acts; every suggested write
carries the confirm hold; depth above 2 appears only at `SAFETY_REPORT`.

### 5.3 `resolve`

```ts
export type TileKind = 'leaf' | 'group' | 'back' | 'empty';
export interface Tile { slot: number; kind: TileKind; id: string; label: string; icon: IconName | null; hint: string;
  why: string | null; write: boolean; confirm?: string; suggested: boolean; on: boolean; cap: string | null }
export interface Tree { title: string; levels: Readonly<Record<string, readonly Tile[]>> }   // key: path joined ('' top, 'join', 'safety/report')
export interface Resolved { tree: Tree; runs: ReadonlyMap<string, { run(): void; recheck(): string | null }> }
```

- **The confirm question.** `resolve` derives `confirm` for every write tile as "Hold to <label>" ("Hold to Block").
- **Top level.** Item *i* sits in slot *i*. A hidden item leaves its slot empty.
- **A drilled group.** The **Back tile takes the group's own slot**, so a flick back the way it came returns (a plan default, section 2a). The children fill
  the other five slots clockwise, starting after the group's slot. Back's hint is the parent's title.
- **Suggestions** (section 8) fill the empty slots of any level, once per opening.
- **A `Ref`** takes `label` and `run` from the ActionDef. `when` and `why` give `why`: open, shut with the reason, or hidden
  when there is no reason. The key cap is the ActionDef's `key`.

### 5.4 Places

| Place | Kind | Items | Anchor | Opens | Lives in |
|---|---|---|---|---|---|
| World focus | `focus` | Refs over FOCUS_ROWS, by the focused kind; `primary` is the focus's primary act, E's tap act today | centre | click (the box's dots, a second tap) or hold (E at the press, the pad's Y, the box) | `ui-radial-places.ts` |
| H menu | `menu` | Me, Social, World, System, plus 2 empty slots | centre | click (an H tap, the Menu button, Start) or hold (H) | `ui-radial-places.ts` |
| Ride | `ride` | Refs `ride-foot`, `ride-bike`, `ride-ship` (three GLOBAL_ROWS) | centre | click or hold (F) | `ui-radial-places.ts` |
| Self | `self` | Ref `ready` (Ready or Sheathe), Ride | centre | click (a tap on oneself, N) or hold (D-pad left) | `world-kit.ts` |
| Slot | `slot` | Own: the class's pool, three at most, `effect: 'self'` | centre | `'press'`, `still: 'primary'`, `passMoves`, `faces` | `world-kit.ts` |
| Rider | `rider` | section 5.5 | centre | click or hold | `world-rider-menu.ts` |
| Building | `building` | section 5.5 | world | click or hold | the owner chunk, `ui-strategy-radial.ts` |
| District | `district` | Stats, Health, Buildings, Needs, PRs, Council (capital only) | world `town:<civ>` | click or hold | the owner chunk |
| Character | `building` with a character subject | Refs say, ask, inspect, start, stop, errand | world: its building | click | the owner chunk |

- **Store.** `RADIAL_KINDS` gains `building` and `district`. `ui-chart.ts` adds `STRATEGY_RADIALS`, which are refused unless the
  page is in strategy and the role is the owner, are closed by `settle()` when strategy is left, and are exempt from the
  downed-fight refusal and close.
- **Registration.** world.js holds a `Map<RadialKind, factory>` in `ui-radial-places.ts`. The owner chunk registers `building`
  and `district` at mount through the strategy kit (`registerPlace`), as it already takes the PR face through the kit.
  The map pick and the town card pick call `radial.openPlace('building', {id})`, a no-op when nothing is registered (a
  visitor's page). The owner chunk imports the radial modules as types only. Otherwise the bundler moves them into
  `chunk-world.js`, which has almost no room.

### 5.5 Examples

**H menu.** The rows `chat`, `party`, `character`, `controls`, `sound`, `help` and `hud` are new GLOBAL_ROWS in R4, so every
leaf is a Ref.

```ts
export const menuPlace = definePlace<UiCtx>({
  kind: 'menu', title: 'Menu', anchor: { at: 'centre' }, held: { ms: 400 },
  items: [
    { id: 'me', label: 'Me', icon: 'person', children: [
      { act: 'character', icon: 'shirt' }, { act: 'self', icon: 'sword' },
      { act: 'ride-foot' }, { act: 'ride-bike' }, { act: 'ride-ship' } ] },
    { id: 'social', label: 'Social', icon: 'people', children: [
      { act: 'chat' }, { act: 'mail' }, { act: 'party' }, { act: SOCIAL_ACTIONS.voiceOpenMic, icon: 'mic' } ] },
    { id: 'world', label: 'World', icon: 'town', children: [
      { act: 'map' }, { act: 'overview', hint: 'Strategy or Explore' }, { act: 'pvp' } ] },
    { id: 'system', label: 'System', icon: 'gear', children: [
      { act: 'controls' }, { act: 'sound' }, { act: 'help' }, { act: 'hud' } ] },
  ],
});
```

**Rider.** Top level: Message, Follow, Invite, Safety, plus empty slots. Follow holds Go to, Follow (or Stop following) and
Stop them. Safety holds Mute, Block (a write, so the 0.6 s hold) and Report, which holds the reasons. Report sends the report
and then mutes, as today. Invite is hidden, not shut, for a mate or a full party. Mute reads `mutedIds()`; the join state comes
from `MenuDeps` when the radial opens. The places are `Own` leaves over `MenuDeps`. This replaces the rider menu's inline items
and its `reasons` reopen.

**Strategy building** (owner chunk). Face picks are UI navigation, so they are `Own` leaves with `effect: 'nav'`: Thread, Logs,
Metrics, Spans (Admin in a room), PRs. Logs and Metrics are shut with "No telemetry here" when the building has none. The
subject's work actions sit in the card's head as `SubjectActs` does today. A building with an answer waiting suggests it in an
empty slot.

## 6. Anchors and projection

- **Centre.** The point is the viewport centre, clamped. Explore, the Menu and combat use it, and the phone always does.
- **World** (strategy only). The radial's root and the card carry `data-fast="pin" data-id="<building | town:civ>"`. The fast
  layer (`ui-fast.ts`) gets one new branch beside `label`, which reads the scene's `screenOf(id)` on its frame, clamps the point
  (the radial by its reach, the card by its own size), writes left and top only when they changed, and never hides the element.
  Off screen, the last clamped point is kept. `screenOf` gains `town:<civ>` ids. Nothing reaches the store.
- **Why not the existing `anchor` layer** of `ui-fast.ts`: it hides rows beyond its cap, slides them and turns them into edge
  arrows. A ring must stay whole and must not be culled.
- **No centre event.** The executor reads the drawn centre from the pin when an input event arrives and passes it in the event.
  A hold reads from its origin, so a moving map never steals a flick.
- **Under the bell.** A bell row with no building anchors its card to the bell button.

## 7. Strategy without sidebars

### 7.1 Flow

1. A click on a building or its name card (the map pick) sets the subject and opens `radial:building` as a menu. A hold-flick
   picks a face in one gesture.
2. A tile opens the **card** on that face, by the building.
3. A town card or an island plate opens `radial:district`. The plate hit is new: `islands.pickPlate(x, y)` over the plate
   hexes in `world-islands.ts`.
4. A click on empty map closes the radial and the card.
5. Esc steps the card down: full, side, card, none. It then keeps stepping the subject up, building, village, cluster,
   explore, through today's `escStep` and `subjectUp` in `ui-strategy-feed.ts`.

### 7.2 The card

- **Store.** The fact `card: 'none' | 'card' | 'side' | 'full'` arrives in R8. It replaces the `wide` signal and the right
  zone's part of `zone`. `zone` keeps `needs`, `pick`, `map` and `feed` until R9 deletes it. `face`, `subject`, `panelW` and
  `span` stay.
- **Surface `face-card`** replaces `zone:right` in R8: the same element and the same Grip, and the face bodies move as they are.
  Its mount gate in `ui-surfaces.ts` is owner and `card !== 'none'`, in strategy, and in explore too when the card is anchored under the bell (a bell row with no building); the layers `face-card:card`, `:side` and
  `:full` pick the CSS.
- **No two face pickers.** R8 deletes the face tabs in the same PR that makes the honeycomb pick the face. The phone loses the
  right zone's tabs at the same time.
- **Sizes.**
  - `card`: about 380 by 300 px (a plan default), pinned beside the building and flipped to the side with room. Frostpunk's building cards and
    Civilization VI's city panels open by the thing.
  - `side`: today's right panel with the Grip and the camera's `span`.
  - `full`: today's wide view.
- **Full size for every face is new work.** `parseWide` in `ui-wide.ts` widens to every face, and `WideFace` in `ui-faces.tsx`
  draws Thread, Spans and PRs by their own components, beside Metrics and Logs.
- **Keyboard.** The router's `wide` context becomes `card`. Esc and B step the size down by one.
- **Saved view.** `world-keep.ts` keeps its version. At parse, a `wide` value maps to `card: 'full'`; `zone: 'subject'` maps to
  `card: 'side'`, else `card: 'none'`; `zone` is dropped in R9. The replay sends `card`.
- **Phone.** The card is a bottom sheet with two heights (Google Maps' place sheet); `full` covers the screen.

### 7.3 The bell, in strategy and in explore

- **One pure list: `ui-needs.ts`.** `needsList({ gameNeeds, cards, chars, threads, world, place }) -> NeedRow[]`, with
  `NeedRow { key, kind, title, at, pinned, building?, face, decision? }`. It lives in world.js beside `town-marks.ts`, a pure
  import with no DOM, tested in `ui-needs.test.ts`. It replaces the three lists that exist today: the Tracker's rows in
  `ui-explore.tsx`, `needsBundle` in `ui-strategy-feed.ts` and `setNeeds` in `world-chrome.ts`.
- **Readers.** The bell in both modes shows every row. Explore's Tracker strip becomes the bell's count, and its rows live in
  the bell. `facts.needs` is the pinned count, sent once from `world-chrome.ts` where the needs arrive, so the phone counts too.
- **Dedup.** A fleet card row's key is the feed's own id for it (`threadID('card', cardId)` in mountain `internal/feed`: `card-`
  plus the first 16 hex digits of the sha256 of the card id). The browser computes it with `crypto.subtle` when the cards
  arrive. A feed thread with the same key is dropped, and the card row wins, because it can be answered. A card the feed folded
  into its session thread has no thread of its own; that session thread stays as an ordinary, unpinned row.
- **Ranking.** Pinned rows first: waiting decisions, alerts and incidents, and threads that need the owner, by severity and
  then oldest first. Then every other row, newest first by last activity.
- **Polling.** Only while the owner's page is open: the bell reads the feed timeline every 15 s through `ui-posts-data.ts` while strategy or explore shows it,
  the owner's needs every 60 s, never while the tab is hidden, aborted on leaving, doubling to a minute after a failure. The
  I8 allow-list entry in `ui-invariants.contract.test.ts` is reworded to say exactly that.
- **UI.**
  - **Button** at the top right, in both modes. In explore it sits clear of the minimap; the mockup in R9 fixes the exact
    place. Its badge is the pinned count, in amber.
  - **Dropdown:** a header with the world line and its age (and Sign in to fleet when signed out); filter chips from
    `ui-posts-model.ts`; an "n new" row; the rows; a "Show more" footer.
  - **A row** flies the map to its building (strategy) and opens the card on its face: an alert opens Logs, a PR opens PRs, a
    decision or thread opens Thread. A decision answers in place. In explore a row with a building opens strategy on it.
  - **A row with no building** opens its card anchored under the bell, with no fly, in explore as well as strategy. Both this and the row-with-a-building rule are plan defaults (section 2a).
- **Owner only.** Visitors and signed-out players get no bell (a plan default).
  - Shipped patterns: GitHub's and Steam's bells; Civilization VI's pinned "must act" notifications.

### 7.4 Every feature R9 removes, and its new home

| Today | New home |
|---|---|
| Needs you list (left zone) | the bell, pinned rows |
| Feed timeline, tabs, "n new", Show more | the bell: every row, the filter chips, the "n new" row and the pulse, the footer |
| Feed thread page | the card's Thread face (its trust rules kept) |
| Sign in to fleet, world line and age | the bell's header, and a pinned row |
| Explore button | a chip beside the crumb; also Tab, and H, World, Explore |
| Places browsing with health | the district honeycomb's Buildings face (the same rows, with health), and the find bar |
| Find bar, phone | the map's foot on both forms |
| Council's character rows | the capital's district honeycomb Council face (a pick flies to the character's building and opens its honeycomb); a character with open cards also has a pinned bell row |
| Phone rail (five destinations) | gone: the map is full screen, with the bell, the honeycomb and the card sheet |
| Face tabs | the building honeycomb (deleted in R8, not R9) |
| Keys 1 to 4 and Ctrl+[ ] | 1 bell, 2 map, 3 card; Ctrl+[ ] cycles them |
| `?sv=1`, the old view for one load | removed in R9, with its code paths |

Kept: `faceBundles`, `useFace`, `ResidentFace`, `ControlRoom`, `Grip`, `PrsFace`, `WideFace`, the lens chips and `escStep`.
`world-islands.ts` and `world-marks.ts` change only for the plate pick.

## 8. Suggestions: `ui-radial-suggest.ts`

- **Source.** `suggest(c, path): Leaf[]`, where `path` is the level shown, a pure function of the `UiState` plus a few scene asks: a waiting ask, the unread
  counts, the `needsList` pinned count, PvP and the focus's resident. It runs once per opening, inside `resolve`. There is no
  refresh.
- **v1 sources** (none in combat): an ask waiting gives "Answer ask" (write); unread mail or chat gives "Mail (n)" (nav);
  owner needs give "Needs you (n)" (nav, opens the bell); a rider with PvP on both sides gives "Attack" (write); a building
  focus with a resident gives "Talk" (nav). The `slot` and `self` places get none.
- **Where.** Every empty slot at any level. A drilled level gets the suggestions for that group, minus the tiles it already shows. The place's own suggestions come
  before the global ones.
- **Ranking.** Score: needs 3, an ask 2, an unread 1, context 0. Ties go by id, so the order is stable. A suggestion is dropped
  when it is shut, hidden or already shown.
- **Runnable.** Suggestions do not make a radial runnable. A radial whose only tiles are suggestions does not open, and the
  opener's fallback runs.
- **Safety.** A suggested write confirms through the 0.6 s hold like every write. A nav or self suggestion runs at once. Roles
  are checked by the same `when`. The contract test asserts both.
- **Look.** A dashed edge, a spark, the icon in the accent colour, and the hub's line 2 reading "Suggested · why".

## 9. Migration

- **The handle stays** (`ui-radial.tsx`). Each member dispatches an event: `key` maps Esc to `back`, the arrows to `step`, Enter,
  Space and the act key to `pick` (held, to `press`); `dismiss` maps the right button to `back` and any other press outside to
  `close`.
- **R2a, the pure refactor.** The machine runs under the handle. Today's items go through a flat legacy place. Behaviour is
  identical and every existing test passes unchanged (only imports change). `makeRadial` is deleted and its test rewritten
  against the handle. The dist is rebuilt; its diff is reviewed for behaviour only.
- **R2b, the feature.** The places replace `radialItems` (`world-scene-api.ts` becomes `sceneApi.places`, built in `world.ts`
  from the rider, self and slot places). New: the rider's groups, `SAFETY_REPORT`, Block's confirm hold, Back in the group's
  slot, Esc, B and the right button going back, the breadcrumb, and the first attempt's stick, facing and tick. The legacy
  adapter is deleted.
- **Store contract:** unchanged (`overlay: radial:<kind>`), plus the two strategy kinds.
- **Tests that change:** `world-radial.test.ts` (the hex geometry), `world-rider-menu.test.ts` (tests of the place),
  `ui-cues.test.ts` (places, not `radialItems`), `world-router.test.ts` (Back and `passMoves`), `ui-dock.test.ts` (the slots'
  hold rows become press rows in R6), `ui-actions.test.ts` and `ui-catalogue.contract.test.ts` (the new rows and `effect`),
  `ui-invariants.contract.test.ts` (the D-14 test, which now reads the registered places: a work action is reachable in
  strategy through the strategy places' Refs or through `SubjectActs` in the card's head; and the I8 entry in R9),
  `world-keep.test.ts` (the `zone` and `wide` to `card` mapping in R8).
- **The first attempt (PR #419)** is closed unmerged with a comment pointing here. R2b ports its stick, needle and facing and
  rewrites its rider grouping as the rider place. R3 redoes the look from the owner's mockup, using its hex geometry as
  reference only.

## 10. PR sequence

Rules for every PR: one concern, mergeable alone and coherent live; a fresh review, then merge on green CI; every UI PR shows
the owner its mockup first, runs `dev/journeys.mjs` locally before merge, and gets a hands-on look on its final commit
(desktop, and phone at 320, 360 and 390 px, plus the pad).

| # | Repo | Title | Mockup | Fixture and journeys updates |
|---|---|---|---|---|
| R0 | mountain | `docs(plan): 31 radial system`: this plan; amends plan/23 | none | none |
| R1 | ukubi-game | `feat(web): radial machine and item API`: the machine, items and suggest core with tests; `effect` on ActionDef. Nothing calls them yet | none | none |
| R2a | ukubi-game | `refactor(web): the radial runs on its machine` | none | none (behaviour-identical) |
| R2b | ukubi-game | `feat(web): rider groups, Back, confirm hold, stick`, still as pills | M1: the rider top level, Safety, Report and Block's confirm hold in pills, with the breadcrumb | the rider fixture's count and text; new states `radial-drilled`, `radial-confirm` |
| R3 | ukubi-game | `feat(web): honeycomb radial`: hex tiles, hub, notch, empty outlines, dim, phone tiles, reduced motion, icons required | M2: lit, shut, empty, drilled and confirm states at 320, 360, 390 and desktop | tiles stay `button[role=menuitem]` with their label text, so the journeys' radial selectors hold; fixture counts become 6 per level |
| R4 | ukubi-game | `feat(web): H menu groups`: an H tap or the Menu button opens it, H in strategy too; the strip stays inside the panels; new GLOBAL_ROWS | M3: H top level and one group | the journeys' "h-after-close", "hold-h" and the phone's Menu to Settings steps now drill through System; the Menu fixture gets the groups |
| R5 | ukubi-game | `feat(web): context suggestions` | M4: a suggested tile on H and on a rider | new state `radial-suggested` |
| R6 | ukubi-game | `feat(web): combat and E draw at the press`: `'press'` places, `still: primary`, `passMoves` in the router, `SLOT_HOLD_MS` gone | M5: the slot ring while moving | `ui-dock.test.ts` slot rows; a new `slot-flick-cast` journeys step |
| R7 | ukubi-game | `feat(strategy): building and district honeycomb`: kinds, chart guards, `data-fast="pin"`, `town:` screenOf, plate pick, `registerPlace` | M6: a building honeycomb mid-map and at an edge, and a district one | new state `strategy-building-radial` |
| R8 | ukubi-game | `feat(strategy): face card by the building`: the `card` fact, `face-card` replacing `zone:right`, face tabs deleted, card, side and full for every face, saved-view mapping, phone sheet | M7a: card, side, full (Logs, PRs, Thread), the phone sheet | states using `zone:right` move to `face-card`; new `strategy-card-{card,side,full}` |
| R9 | ukubi-game | `feat(strategy)!: bell, sidebars and ?sv=1 removed`: `ui-needs.ts`, the bell in strategy and explore, the I8 entry, section 7.4's moves | M7: the bell closed and open in both modes, and every new home | the Tracker rows read `needsList`; the zone and rail expectations become `bell`; new state `bell-open` |
| R10 | mountain | `docs(plan): 23/24/30 amended for the radial system` | none | none |

**Where the code lives.**
- world.js: `ui-radial-machine.ts`, `ui-radial-items.ts`, `ui-radial-suggest.ts`, `ui-radial-places.ts`, `ui-radial.tsx`,
  `world-radial.ts`, `ui-needs.ts`, and the places in `world-rider-menu.ts` and `world-kit.ts`.
- ui-owner.js: `ui-strategy-radial.ts`, `ui-bell.tsx`, `ui-strategy-card.tsx`.

## 11. Budgets

Each PR measures `dev/budgets.sh` and raises a budget in the PR that crosses it, with the reason in the commit. The numbers
below are the 2026-12-05 baseline and estimates; the measured number wins.

| Bundle | Today | Budget | Expectation |
|---|---|---|---|
| world.js | about 2.50 MB | about 2.51 MB, 14 KB left | R2a to R6 add roughly 18 to 22 KB, so the budget is crossed around R2b or R3. Raise it there to the measured size plus 1%. The world build is not minified; minifying would be a separate concern and is not proposed here |
| ui-owner.js | about 339 KB | 340,000 B | crossed in R7: raise it then. R9 gives some back (its removals are larger than the bell): lower the budget in R9 to the measured size plus 2% |
| chunk-world.js | about 52.5 KB | 53,000 B | must not move. The owner chunk imports radial types only and takes the code through the kit; each strategy PR's review checks this chunk's size |

The honeycomb's look measured about 4.3 KB on the first attempt. The machine and items enter the bundle in R2a (about 6 to
9 KB).

## 12. Not doing

- A dwell-drill, a pause-to-drill timer, or the marking-menu `armed` phase.
- A feature flag for the rollout.
- A general depth of 3, a second confirm style, or a per-item confirm switch.
- Combat suggestions in v1, and a suggestion refresh.
- A rider anchor: the rider radial is at the centre.
- Pausing the world while a radial is open.
- Minifying the world build.
