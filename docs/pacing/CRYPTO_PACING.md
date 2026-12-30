# Crypto pacing over hours

`src/pacing/pacing.blood` spreads a number of visits over a window of hours without bursts.

- The window is split into `count` equal slots of `window_secs / count` seconds.
- Each visit `i` sits at `start + i * slot + jitter`, where `jitter` is in `0..slot-1` and comes
  from `rng.range(seed, "traffickit.pacing.v1", i, 0, slot - 1)`.
- The jitter stream is BLAKE3 keyed derivation with its own context string
  (`traffickit.pacing.v1`) over `(seed, counter)`, so pacing has a separate crypto stream from
  page order, profile noise and referrer queries.
- Visits are strictly increasing, each is inside `[start, start + window)`, and the closest gap
  is at least `slot / second`-scale (for 60 visits over 24h, at least about 24 minutes; the
  shortest gap in the example 18 visits over 6h was 246s).
- If there are more visits than seconds in the window, it falls back to one visit per second
  from `start`.
- `hours_of(times)` rounds the span up to whole hours; `min_gap(times)` reports the closest gap.

Seeds: the plan seed (`--seed`) is the input. Change it to get a different pacing, page order,
profile set and referrer set. The GitHub fingerprint workflow uses the run number as its seed.

For live runs, `crawl` sends visits in plan order and does not yet sleep until each `at` time;
use the plan times with an external scheduler or wait for the runner loop (a documented gap).
