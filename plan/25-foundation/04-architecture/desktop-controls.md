# ADR: desktop controls, an action camera with a locked cursor

Status: owner-confirmed 2026-12-01 (interview, then a doubt cycle whose findings the owner settled the same day). It
is the input side of the desktop games program (`../06-roadmap/sim-world-build.md`, rows G-22 to G-24 in
`../06-roadmap/decisions.md`). Phone controls are not part of it, except one: G-23 turns the phone's Speed button
into the ride boost.

## Context

Desktop play has one mouse button with many meanings. A click walks, selects, engages, grabs the pointer lock on the
ship, or taps a panel, depending on what is under it. The engage auto-walk and click-to-walk drive the character
without the player steering. That does not fit Tower Trials, Wave Pit or the bike race (G-01 to G-21), where the
server steps the player's own inputs and every input must be a deliberate one.

The ship already uses pointer lock and mouse steering, and the owner loves how it handles in combat and races.
27 shipped games were read for patterns (sources at the end). Black Desert, Throne and Liberty and Genshin use a locked
action camera; Guild Wars 2 offers one as an opt-in mode over a free cursor. Throne and Liberty and Genshin show the cursor on Alt.

## Decision

Desktop moves to an action camera with a locked cursor. The mouse turns the camera, WASD moves, and the phone keeps
its tap controls. The owner's picks:

1. **Camera.** The cursor is locked. The mouse turns the camera.
2. **Aim.** An LMB swing goes the way the camera faces. If a mob stands in a cone of about 45 degrees and in reach,
   the character turns toward it first (the soft snap, sent as a `yaw` input). Ranged gets a light assist. Q hard-locks
   one target.
3. **Interact.** Proximity. The thing nearest the body within reach gets the prompt, and E acts. When several are in
   reach, the one nearest the screen centre wins, so the player turns the camera to choose.
4. **Skills.** 1 and 2 are skills (3 is kept for a third skill; none exists yet), R is the ultimate. V is the roll.
5. **Build.** B toggles a build mode: a hammer in hand and a ghost piece at the camera's aim. LMB places, R rotates,
   1 to 9 or the wheel picks a piece, RMB or Esc exits. Combat keys are off in build mode. E hold still gathers the
   nearest node outside build mode.
6. **Rides.** Foot and bike drive with WASD and the mouse turns the camera. The ship keeps mouse steering; LMB fires.
7. **Cursor.** Hold Alt for a software cursor that clicks UI or any thing on screen. Opening a panel, chat (Enter) or
   the Menu frees the cursor. Esc releases the lock and opens the pause menu.

## Key map

| Input | Foot | Bike | Ship |
|---|---|---|---|
| Mouse | camera | camera | steers heading |
| WASD | move (run by default) | steer | W/S thrust |
| Space | jump (double jump) | hop | up |
| C | crouch / slide | - | down |
| V | roll (movement only) | - | - |
| Shift | - | boost, with a cost | boost, with a cost |
| LMB | attack / combo (soft snap) | - | fire |
| RMB | aim / skill 1 | - | - |
| Q | lock-on | - | lock-on |
| 1 2 | skills (3 kept for a third skill) | same | same |
| R tap | ultimate | - | - |
| R hold | Tower Trials course respawn | - | - |
| E tap | act on the nearest thing | same | same |
| E hold | the prompted thing's hold verb: a channel (gather, revive), or the radial when it has several verbs | same | same |
| F tap / hold | mount or dismount / ride wheel | same | same |
| B | build mode | - | - |
| Alt hold | free cursor | same | same |
| Enter | chat | same | same |
| Tab | overview (unchanged) | same | same |
| Esc | release the lock, pause menu | same | same |
| Wheel | zoom | same | same |

Notes on the table:
- The roll is today's `roll` input. It moves the character and gives no invulnerability. Dodge invulnerability stays
  the Rogue's skill and guard stays the Knight's (G-24). No class is rebalanced.
- Shift on a ride is a boost above full speed, with a meter or cooldown (G-23). Letting go of W coasts; there is no
  cruise or slow key on desktop. The owner may revisit this.
- The Windows check (owner, 2026-12-01, one Chromium browser): holding Alt kept the lock and the focus, so Alt is the
  cursor key. Five Shift presses opened Sticky Keys, which took the focus and dropped the lock, so the roll's default
  is V and Shift stays bindable. The owner closed the key question there: no Firefox run, and players rebind any key
  in the Controls panel. The original line follows.
- Alt is the default cursor key if `preventDefault` on Alt holds in the Windows spike (Chrome and Firefox). If it does
  not, the backtick key toggles the cursor instead.
- The double-tap rolls are removed. Digit1 to 3 are open to rebinding. The stale `COMMAND_LETTERS` go.
- A kept-or-freed table for H, N, M, Z, P, `\`, ?, Y/N, T, G, V and X is written in the M2c PR, so no key is lost by
  accident.
- Gamepad homes for roll, aim and lock are proposed in the M2c PR and shown to the owner before that PR merges, so
  they constrain nothing on the keyboard later. B is fixed as Esc.

## Rules

- The click that grabs the lock never attacks.
- Ctrl is never a held key, because Ctrl+W closes the tab.
- Mobs and riders are never E candidates. They are reached by the swing, the snap and Q.
- An open panel shows a software cursor while the lock is kept.
- Radials close on release, not on Esc.
- Losing the lock shows a "click to resume" veil. It does not pause, because the game is multiplayer.
- If the browser refuses the lock, fall back to drag-to-orbit.
- Alt+click on the ground keeps the pathfinder "walk here" as an accessibility path, and the map waypoint stays.
  Mouse buttons are allowed in bindings.
- PvP: the snap and lock-on skip riders unless both have PvP on. There is no hard lock in PvP until the duel is
  unparked.
- Tower Trials: the course respawn moves to R hold, so an R tap is always the ultimate.

## Alternatives rejected

- **An explore and action toggle.** Two control sets, and players lose track of which is on. Guild Wars 2 hides its
  own toggle and players complain.
- **A tool hotbar.** Four classes with combos fit it poorly.
- **Crosshair plus RMB to interact.** It clashes with the aim and skill on RMB.
- **A camera that steers the rides.** Odd for a bike, and the ship's mouse steering is loved.
- **Click-to-fly on the ship.** LMB fire replaces it.
- **Shift as dodge with invulnerability.** It would move a class skill into a movement key. Owner B: Shift is the
  existing roll.

## Consequences

- Desktop engage auto-walk and click-to-walk are deleted. The phone keeps its walk-target producers.
- The ship's pointer lock becomes the lock used everywhere.
- Build mode returns, which needs UI work.
- The scheme is built as the M2c desktop input producers (`../06-roadmap/sim-world-build.md`), so every pose mover is
  an input producer before P2 and the shadow test.
- The ride boost is a rules change. It touches the ruleset hash, and the race boards are re-keyed by it (G-23).
- Plan/23 decision 3 is amended for proximity E and the E-hold rule, and its desktop acceptance lines are superseded.
- Stale comments about click-to-walk and the old key list go.

## Out of scope

- Phone controls, apart from the Speed button becoming the ride boost (G-23).
- Gamepad mapping beyond the roll, aim and lock homes proposed in M2c. It is derived 1:1 later and shown to the owner before building.
- Combo timing and hit-stop (slice B, part of M4).
- Key rebinding beyond what exists today, apart from the opened Digit1 to 3 and mouse buttons.

## Browser constraints

- `requestPointerLock()` needs a user gesture. The click that gets the lock is swallowed.
- Esc always releases the lock and the page cannot stop it. So Esc means pause and menu, and never carries a verb.
- A re-lock right after a user's Esc fails for about 1 to 2 seconds in Chromium. Re-lock only on a fresh click, catch
  the rejection, and show "click again".
- Keeping the lock and drawing a software cursor on Alt avoids the release and re-lock cycle.
- Chrome may prompt for pointer lock. The "click to resume" veil must handle a denial.
- `unadjustedMovement: true` can throw `NotSupportedError`. Retry without it.
- Keyboard Lock works only in fullscreen and only in Chromium, so Ctrl+W, Ctrl+T and Ctrl+Tab stay with the browser.
- Do not bind F1, F5, F11 or F12. `preventDefault` on Tab and Space, and cancel `contextmenu` for RMB.
- Alt on Windows Firefox focuses the menu bar. `preventDefault` on keydown and keyup, and verify.
- Windows Sticky Keys can trigger on five Shift presses. The spike tests it. If it triggers, the default roll moves
  and Shift stays bindable.
- The first step of the build is a Windows spike on Chrome and Firefox: Alt `preventDefault`, then Sticky Keys.

## Shipped references

Full notes and links: `controls-games.md` in the research set (27 games).
- Guild Wars 2 action camera: locked cursor, centre reticle, LMB skill 1, RMB locks the target; the toggle is hidden.
- Black Desert Online: a locked action camera by default; Ctrl toggles the cursor, which ukubi cannot copy (Ctrl+W).
- Throne and Liberty: action and classic modes, Alt brings up the cursor.
- Genshin Impact: locked camera, hold Alt for the cursor, E skill, Q burst.
- Enshrouded: a hammer in hand, a ghost piece, LMB places, R rotates.
- Once Human: B enters a separate build mode.
- Palworld, Once Human and Hytale: roll or crouch on Ctrl, which is a trap in a browser, so ukubi uses C.
- Minecraft: Esc as the pause menu. The first-click lock is a browser rule (the research's browser constraints), not
  Minecraft's.
