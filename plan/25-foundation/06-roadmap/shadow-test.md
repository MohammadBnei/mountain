# Shadow test protocol (gate between M3 and M4)

Status: written 2026-11-30 (decision G-04). It replaces the two-phone test of W8-a. The thresholds are fixed here,
before M3 merges, so the result cannot bend them.

## What it decides

Whether the realm may take movement authority (M4, phase C) for foot and bike on open land. In phase B the realm
already steps every input in shadow and logs where it disagrees with the page; this test reads those logs and the
players' feel.

## Setup

- **Players:** the owner and one friend, each on a desktop, on separate home networks and ISPs. No LAN, no VPN.
- **Build:** the M3d commit on the live realm, phase B on (inputs beside poses, shadow step, divergence log, time
  dilation), phase C off.
- **Metrics:** the OTLP metrics of M3c, read per instance: step p99, divergences above tolerance, correction size,
  reconciles, input underruns, dilation, bytes per player. Page counters for reconciles and underruns.
- **Network probe numbers** (step 1 of the program) are the baseline for RTT, jitter and loss.

## Sessions

Three sessions of 20 minutes, each on a different evening. Each session plays the same scripted segments, then free
play:

1. Foot: sprint, jumps, mantle, slide and roll along a marked route.
2. Bike: a lap with kickers and tight turns; one segment side by side.
3. Fight: both players fight one mob pack, then a short duel.
4. Crossings: a door, a Go-to, a respawn.
5. Free play for the rest of the session.

One of the three sessions runs with 150 ms added latency and 1% loss injected on one player's side (browser devtools
or a local shaper).

Two extra riders (bots or a second tab each) bring the instance to 4 riders for the step budget.

## Pass, per session

All four must hold:

- fewer than 1 divergence per minute above the reconcile tolerance, per player;
- fewer than 1% of server ticks with an input underrun;
- step p99 under 4 ms at 4 riders;
- neither player noticed a correction (asked after each segment: "did anything snap or rubber-band?").

## Outcome

- **Pass (at least 2 of 3 sessions):** M4 starts.
- **Fail (2 or 3 sessions fail):** fall back to W8-lite. The realm keeps the pose claim; runs are scored by a
  pose-claim judge on a separate board hash; the divergence log stays to find the cause.
- A failed threshold names its cause in a short note under `07-spikes/` before any retry.

## After

The sessions are also playtest milestone P3 (a play night). Results, numbers and both players' notes go in a row of
`decisions.md`.
