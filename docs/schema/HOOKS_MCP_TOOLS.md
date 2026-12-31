# schema.yaml: tables, MCP tools, hooks and actions

`schema.yaml` is the one source. It borrows the conventions of the sibling repos:

- **REPOS/CyberGTM** — `version: 1`, `enums`, `tables` with columns/pk/refs/defaults,
  `indexes`, and `mcp` tools with `required` and `props`.
- **REPOS/CyberKit and REPOS/BreachKit** — `schema.yml` actions with `name`, `meantToDo`,
  `entry`, `run`, `writes`, `tablesTouched` and `constraints`.
- **REPOS/log** — agent hooks with `SessionStart`, `PreInvocation` (not used here),
  `PreToolUse` with a `matcher`, `PostToolUse` and `Stop`, each a command with a timeout.

## Sections

1. `enums` — fingerprint_state, plan_state, visit_state, visit_source, run_state.
2. `tables` — fingerprints, profiles, plans, pages, referrers, visits, sessions, cookies,
   session_events, proxies, runs. These are the
   SQLite schema of `data/traffickit.db`; `src/store/constants.blood` holds the matching
   `CREATE TABLE` statements and `src/store/types.blood` holds one `sql.Row` Blood struct per
   table. `visits` also carries a snapshot of the visitor fields so a plan replays on its own.
   JSON is only used at the edges (`--from`, `--json`, `--out`).
3. `mcp.tools` — eleven tools, each wrapping a CLI command:
   `fingerprintsSummary` (fingerprints --country ...), `fingerprintsRefresh`
   (fingerprints --synth ...), `profileDerive` (profile ID), `tlsDigest` (tls NAME),
   `pagesList` (pages FILE), `trafficPlan` (plan TARGET ...), `trafficCrawl` (crawl PLAN),
   `proxiesList` (proxies), `proxiesStore` (proxies FILE), `tagsCheck` (tags URL), `visitOnce` (visit URL).
   `src/generated/tools.blood` holds `TOOL_*` constants with the same names; it is kept in
   step by hand (CyberGTM generated it with Bun; TrafficKit stays Blood-only).
4. `hooks.log_hooks` — the same event shape as log's `.agents/hooks.json`, with commands that
   call the built CLI:
   - SessionStart: `./traffickit.exe version`
   - PostToolUse (matcher `mcp_traffickit_fingerprintsRefresh|run_command`): `fingerprints --json`
   - Stop: `version`
   The host plugin that fires hooks is not part of this repo; the definitions are the contract.
5. `actions` - refreshFingerprints, scopeFingerprints, discoverPages, planTraffic, crawlPlan,
   listProxies, storeProxies, checkTags,
   with constraints. `crawlPlan` says plainly: `crawl` is always live, navigation stays on
   planned/same-host URLs, page JavaScript runs in blood-browser so the site's analytics counts
   each visit (unlabelled, with a Google `Referer`), no forms/auth, **robots.txt not checked on
   follow-up links** (`plan` filters planned pages by it).

## MCP transport

There is no separate MCP stdio server yet. Each MCP tool maps 1:1 to an implemented CLI command,
so a thin Blood MCP stdio layer (Blood has an `mcp` package) can expose them without new logic.
