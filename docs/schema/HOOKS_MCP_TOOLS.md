# schema.yaml: databases, tables, MCP tools, hooks and actions

`schema.yaml` is the one source. It borrows the conventions of the sibling repos:

- **REPOS/CyberGTM** — `version: 1`, `enums`, `tables` with columns/pk/refs/defaults,
  `indexes`, and `mcp` tools with `required` and `props`.
- **REPOS/CyberKit and REPOS/BreachKit** — `schema.yml` actions with `name`, `meantToDo`,
  `entry`, `run`, `writes`, `tablesTouched` and `constraints`.
- **REPOS/log** — agent hooks with `SessionStart`, `PreInvocation` (not used here),
  `PreToolUse` with a `matcher`, `PostToolUse` and `Stop`, each a command with a timeout.

## Sections

1. `databases` — three split SQLite stores, each owning disjoint tables:
   - `data/pool.db` (`pool`): `fingerprints`, `profiles`, `proxies`, `pool_claims`, `pool_runs`.
   - `data/persona.db` (`persona`): `personas` (`first_name`, `last_name`, `country`, `language`, `review`, `stars` 1–5, `status` in `draft | success | failed | error`, and unique `idempotency_key` referencing `pool_claims.idempotency_key`).
   - `data/traffickit.db` (`traffickit`): `plans`, `pages`, `referrers`, `visits`, `sessions`, `cookies`, `session_events`, `runs`.
2. `enums` — `fingerprint_state`, `plan_state`, `visit_state`, `visit_source` (`google`, `tiktok`,
   `instagram`, `facebook`, `direct`), `run_state`, `persona_status`, `claim_state`.
3. `tables` — every table declares `database: pool | persona | traffickit`.
   `src/store/constants.blood` holds the matching `pool_schema_statements`,
   `persona_schema_statements` and `plan_schema_statements`, and `src/store/types.blood`
   holds one `sql.Row` Blood struct per table. JSON is only used at the edges (`--from`, `--json`, `--out`).
4. `mcp.tools` — sixteen tools, each wrapping a CLI command:
   `fingerprintsSummary`, `fingerprintsRefresh`, `profileDerive`, `tlsDigest`, `pagesList`,
   `trafficPlan`, `trafficCrawl`, `proxiesList`, `proxiesStore`, `personasList`, `personasSynth`,
   `personaAdd`, `personaClaim`, `personaStatus`, `tagsCheck`, `visitOnce`.
   `src/generated/tools.blood` holds `TOOL_*` and `ACTION_*` constants with the same names; it is
   kept in step by hand (TrafficKit stays Blood-only).
5. `hooks.log_hooks` — the same event shape as log's `.agents/hooks.json`, with commands that
   call the built CLI (`version`, `fingerprints --json`).
6. `actions` — `refreshFingerprints`, `scopeFingerprints`, `discoverPages`, `planTraffic`,
   `crawlPlan`, `listProxies`, `storeProxies`, `listPersonas`, `synthPersonas`, `addPersona`,
   `claimPoolIdentity`, `setPersonaStatus`, `checkTags`.

## Idempotency across `persona.db` and `pool.db`

- `personas.idempotency_key` is `UNIQUE` in `data/persona.db`: re-running `persona-add` with the
  same key returns the existing persona row instead of inserting duplicates.
- `pool_claims.idempotency_key` is the `PRIMARY KEY` in `data/pool.db`: `persona-claim` (or
  `persona-add --claim`) allocates a country-matched `(fingerprint_id, profile_id, proxy_id)` in
  one SQLite write transaction on first call, and returns that exact same claim on every retry.

## MCP transport

There is no separate MCP stdio server yet. Each MCP tool maps 1:1 to an implemented CLI command,
so a thin Blood MCP stdio layer (Blood has an `mcp` package) can expose them without new logic.
