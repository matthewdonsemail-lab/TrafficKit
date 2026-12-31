# `judge`: evidence and limits

[Module](__research__.md) · [Plan](../../../plans/src/tags/judge.md) ·
[Invariants](../../../plans/src/tags/judge.md#invariants)

[Source](../../../src/tags/tags.blood) · [Lean model](../../../src/tags/TagVerdict.model/TagVerdict.lean)

## Evidence

Observed on 31 Dec 2026 with blood-browser 0.1.3 and a local build of cyber.cheatingkit.com:

| Page | Verdict | Exit |
| --- | --- | --- |
| Local build, Google's tag host reachable | `Started`: GTM-MMNN898K, G-S8LVCQKZZ3 | 0 |
| Same build, tag host blocked | `DidNotStart`: GTM-MMNN898K | 1 |
| Plain page | `NoTags` | 1 |
| 404 | `ServerError` | 1 |
| Body stalls half way | `Unfinished` | 1 |
| Live site, 530 | `ServerError` | 1 |

Before the change, the blocked and stalled pages printed "tags started: none", and every failure
exited 0.

## Proof strategy

1. Model `judge` branch for branch in Lean, with the status as any natural number.
2. Prove both exact conditions by case split on the four facts and `omega` on the status.
3. Check `#print axioms`: only `propext`; no `sorry`.
4. Confirm the checker can say no: the false claim "no tags means status 200" is rejected, with a
   status from 201 to 299 as the counterexample.
5. Confirm the test can fail: letting a started tag hide a missing one breaks the 16,000-case test.

## Limits

- No independent review of the proof was run.
- The proof does not cover the browser, the in-page scripts, or tags served from another host.
