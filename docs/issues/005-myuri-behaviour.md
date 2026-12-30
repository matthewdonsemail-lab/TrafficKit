# Port Myuri human-like cursor, keyboard and scroll behaviour into plans

## Summary

TrafficKit plans `dwell_min_ms`, `scroll_pct`, `pages_in_session` and `bounce_pct`,
but does not plan how a person moves the pointer, turns the wheel or types. The
library proposed for this is [`JWriter20/Myuri`](https://github.com/JWriter20/Myuri):
an API-agnostic, seeded model of human cursor trajectories, wheel scrolling,
clicks and keyboard rhythm. It is not a browser driver; a driver supplies
`move`, `click`, `wheel`, `press` and `evaluate` functions.

Vendor it, port the pure planning models to Blood, attach the resulting action
timeline to each plan visit in SQLite, and use the timeline when driving the
live crawl. The real page HTML must be read at plan/live time so link targets
and scroll targets come from the site, not from a static page list alone.

## Vendor entry

- Source: https://github.com/JWriter20/Myuri
- Vendored at `vendors/myuri`, commit `59d3fc94346478c24b3e243f5916ab2285c114`.
- Licence: GNU LGPL-3.0. Keep the licence and NOTICE; the Blood port is derived
  from this code. See `vendors/myuri/LICENSE` and `vendors/myuri/NOTICE`.
- Layout: TypeScript `js/src` (reference), Python `python/src/myuri` (the port
  source), `fidelity/` comparison tools, recorded demo scripts.

## What Myuri does

- **Seed -> profile** (`profile.py`): 12 traits drawn in fixed order from a
  seeded Mulberry32 stream (mouse speed, overshoot, scroll speed, typing wpm,
  pauses) within +-20% of defaults.
- **Cursor** (`geometry.py` + `plan.py`): recorded human paths from the
  separate `cursory` package (more than 600 KB of recorded data), report-point
  timings, overshoot and correction for long moves.
- **Click** (`motion/click_model.py`): fitted lognormal timings for pre-click
  dwell, button hold, multi-click gap and retry pause.
- **Wheel** (`motion/wheel_model.py`): notched wheel for Windows/Linux, and
  accelerated 20 ms line frames for macOS. Same seed -> same events as Python
  and TypeScript.
- **Typing** (`typing_engine/`): Markov typo model, fitted bigram table and
  keystroke timing with pauses.

## Port in Blood (this pass)

Files under `src/behaviour/`:

- `rng.blood`: exact Mulberry32 stream and Box-Muller Gaussian; verified
  against Myuri seed 1234.
- `profile.blood`: exact trait draw order; verified against Myuri seed 1234.
- `wheel.blood`: exact notched and macOS wheel models; verified event-for-event
  against Myuri for seeds 1234 (1200 px) and 7 (600 px).
- `cursor.blood`: exact click timings and overshoot/correction timing; cursor
  stroke is an analytic curved report path because the recorded `cursory`
  trajectories are a separate package and not vendored.
- `keyboard.blood`: seeded ASCII keystroke rhythm with jitter, hesitation
  pauses, and a simple typo/backspace/correction. The full Markov typer and
  bigram table are not ported.
- `plan.blood`: `visit_behaviour(seed, os, viewport, scroll_pct, dwell_ms)`
  returns a JSON timeline of `move`, `scroll`, `click` and `key` steps with
  viewport coordinates and millisecond times.

Plan integration:

- `Visit.behaviour` (`src/traffic/types.blood`) holds the timeline; built in
  `traffic.build_plan` from the visit seed, OS, viewport, scroll depth and
  dwell.
- `visits.behaviour` text column in `schema.yaml` / `src/store/constants.blood`
  and `VisitRow`; old DBs gain the column with an `ALTER TABLE` fallback.
- Dry-run prints step count, scroll pixels/events and total time per visit.
- Tests: exact Myuri vectors for RNG, traits and wheel; click seed 5; cursor
  overshoot ends on target; typing determinism; plan save/load round-trips the
  behaviour timeline.

## Outline to completion

1. **Read real page HTML at plan time.** Fetch each selected page once (same
   host, robots checked), parse title/links (`src/crawl/seo.blood`), and keep
   the real link URLs and element rectangles for click targets. No static
   guesses.
2. **Target real links in the timeline.** For each follow-up page, choose an
   in-page anchor from the landed HTML, compute its viewport box, move the
   cursor to a point in the box, click it, then navigate. Scroll to bring the
   target into view using the wheel model, and dwell between actions.
3. **Play the timeline in the live transport.** Use the step times as waits
   and scroll positions in the Blood HTTP/2 transport; store actual sent
   action counts, scroll pixels and dwell in `session_events`/`visits`.
4. **Match Myuri more closely (optional follow-up).** Vendor `cursory`
   trajectory data and selection logic for recorded mouse paths; port the full
   Markov typer and bigram table for form typing. Typing is not needed for the
   Example GET-only visits.
5. **Browser driver seam.** Keep the timeline driver-agnostic (`move`,
   `click`, `wheel`, `press`, `evaluate`) so a future optional browser driver
   can replay the same steps; the Blood-only runtime stays the default.
6. **Example Vietnam test.** Build a VN plan from the real `/vi` HTML pages;
   check each visit has move/scroll/click/dwell steps covering the planned
   `scroll_pct`, targets are real internal links, and a dry-run shows the
   expected timeline.

## Acceptance

- [x] Myuri cloned under `vendors/myuri`; licence and commit listed in
      `vendors/README.md` and `docs/libraries/NON_BLOOD_LIBRARIES.md`.
- [x] Blood RNG, traits, wheel and click match Myuri vectors for the same seed.
- [x] Each planned visit has a `behaviour` timeline stored in SQLite and
      printed in dry-run.
- [ ] Plan-time HTML extraction supplies real link targets for cursor/click.
- [ ] Live crawl executes scroll, dwell and click timing and records what it
      sent; verified against the Example `/vi` pages.
- [ ] Follow-up: vendor `cursory` and decide whether full recorded trajectories
      and the full Markov typer are needed.

---

Filed: https://github.com/matthewdonsemail-lab/TrafficKit/issues/5
