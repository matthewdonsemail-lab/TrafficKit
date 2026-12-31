Status: draft

# `judge` Specification

| Author(s) | Tags |
| --- | --- |
| TrafficKit | `tags`, `verdict`, `model-proof` |

# Summary

- **What it does:** Decides what a tag check may claim about a page, so a check that saw nothing can't look like a pass.
- **Entrypoints:**
  - `judge(answered, status, written, started, missing)` → `judge`: Turns five facts about a loaded page into one of six verdicts.

[Module](__plan__.md) · [Research](../../../research/src/tags/judge.md) · [Proof strategy](../../../research/src/tags/judge.md#proof-strategy) · [Source](../../../src/tags/tags.blood)

```mermaid
flowchart LR
  B["blood-browser opens the page"] --> R["report: status, finished, tags asked for, tags started"]
  R --> J{"judge"}
  J -->|"finished, every tag started"| S["Started: exit 0"]
  J -->|"anything else"| X["a reason: exit 1"]
```

**Caption:** Only one verdict exits 0. Every other one says why.

The function is pure. It trusts the report it is given: the browser and the two in-page scripts collect the facts.

## Decisions

- **Is the formal check on Blood itself or on a model?** Blood has no registered PDD Kit proof backend. **Answer:** prove a Lean model of the same branches and run the Blood function on every status from 0 to 999 with every combination of the other four facts.
- **Does a page with no tags exit 0?** Assumed. **Answer:** no. The command answers "do my tags fire", so "no tags" exits 1 with its own message.

# Entrypoints

## 1. `judge(answered, status, written, started, missing)` → [`judge`](../../../src/tags/tags.blood)

- **Description:** Turns five facts about a loaded page into one of six verdicts.

### Formal Spec

<details>
<summary>Formal spec</summary>

Not written yet. Blood has no proof backend; the invariants are checked through the Lean model below.

</details>

### Invariants

<details>
<summary>A pass means exactly: the page answered with a 2xx status and finished, a tag started, and none it asked for is missing</summary>

```mermaid
flowchart LR
  G["200, finished, started, none missing"] --> S["Started"]
  M["200, finished, started, one missing"] --> D["DidNotStart"]
```

**Caption:** One missing tag is enough to stop a pass, even when another tag started.

**Formal spec**

[`TagVerdict.lean`](../../../src/tags/TagVerdict.model/TagVerdict.lean)

```lean
-- proposed
-- Lean model excerpt (pdd-kit reads TLA+ as a formal model, not Lean)
theorem started_iff (a : Bool) (s : Nat) (w t m : Bool) :
    judge a s w t m = .started ↔ Conclusive a s w ∧ t = true ∧ m = false
theorem missing_never_passes (a : Bool) (s : Nat) (w t : Bool) :
    judge a s w t true ≠ .started ∧ judge a s w t true ≠ .noTags
```

**Tests**

<details>
<summary>Scenario: every status and page state gets the verdict the proven rule gives</summary>

```gherkin
@unit @passed
Scenario: every status and page state gets the verdict the proven rule gives
  Given every status from 0 to 999 and all 16 combinations of the other four facts
  When  judge runs on each of the 16,000 inputs
  Then  Started appears exactly for a finished 2xx page with a started tag and none missing
```

</details>

<details>
<summary>Scenario: a tag script that never loaded is a problem, not a page without tags</summary>

```gherkin
@unit @passed
Scenario: a tag script that never loaded is a problem, not a page without tags
  Given a finished page with status 200 that asks for GTM-MMNN898K
  When  that tag never starts
  Then  the verdict is DidNotStart and GTM-MMNN898K is listed as missing
```

</details>

</details>

<details>
<summary>"No tags" means exactly: the page answered with a 2xx status and finished, and it neither asked for nor started a tag</summary>

```mermaid
flowchart LR
  P["200, finished, nothing asked for"] --> N["NoTags"]
  E["530"] --> S["ServerError"]
  U["200, not finished"] --> F["Unfinished"]
  Q["no answer"] --> L["NotLoaded"]
```

**Caption:** An error page, an unfinished page and silence each get their own verdict.

**Formal spec**

[`TagVerdict.lean`](../../../src/tags/TagVerdict.model/TagVerdict.lean)

```lean
-- proposed
-- Lean model excerpt (pdd-kit reads TLA+ as a formal model, not Lean)
theorem noTags_iff (a : Bool) (s : Nat) (w t m : Bool) :
    judge a s w t m = .noTags ↔ Conclusive a s w ∧ t = false ∧ m = false
theorem down_site_not_claimed (a w t m : Bool) :
    judge a 530 w t m = .notLoaded ∨ judge a 530 w t m = .serverError
```

**Tests**

<details>
<summary>Scenario: an unfinished page, an error page and silence never read as no tags</summary>

```gherkin
@unit @passed
Scenario: an unfinished page, an error page and silence never read as no tags
  Given an unfinished page, a 530 answer, an empty report and a failed fetch
  When  each is judged
  Then  the verdicts are Unfinished, ServerError, NotLoaded and NotLoaded
```

</details>

</details>

# Glossary

<details>
<summary>Glossary</summary>

Shared vocabulary for humans and agents.

## Tag check

**Conclusive**:
The page answered, its status is 200 to 299, and the whole page was written into the browser.

**Asked for**:
A tag id in the address of a script the page loads from `www.googletagmanager.com`.

**Started**:
The tag registered itself in `google_tag_manager`. It doesn't mean Google received anything.

**Missing**:
A tag the page asked for that did not start.

## Relationships

- A **Started** verdict needs a **Conclusive** page and no **Missing** tag.

## Flagged ambiguities

- "None" meant both "the page has no tags" and "no tag was seen". Settled: `NoTags` is only the first.

## Trusted Computing Base

**Page facts** *(assumed)*:
blood-browser and the in-page scripts report the five facts truthfully. A tag loaded from another host is not seen as asked for. → [`constants.blood`](../../../src/tags/constants.blood)

**Blood function** *(assumed)*:
The proof is about the Lean model. The 16,000-case test ties it to the Blood function for status 0 to 999. → [`tags_tests.blood`](../../../src/tags/tags_tests.blood)

</details>
