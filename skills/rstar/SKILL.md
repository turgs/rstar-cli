---
name: rstar
description: |
  Interact with ReceptionStar via the rstar CLI and stdio MCP. Use for practice
  identity, clients (including callouts, significant dates, and session counters), calendar (appointments),
  billing (invoices/unbilled/tax types and mode), settings (locations and
  practitioners), reports (tax summary), and (as the catalog grows) clinical
  metadata, intake, search, and webhooks.
triggers:
  - rstar
  - /rstar
  - receptionstar
  - reception star
  - practice clients
  - list clients
  - appointments
  - invoices
invocable: true
argument-hint: "[action] [args...]"
---

# /rstar - ReceptionStar agent skill

## Agent invariants

**MUST follow these rules:**

1. **Discover before inventing.** Start with `rstar commands --json`, `rstar help --agent`, or MCP `describe` on a domain tool. Do not guess endpoint paths.
2. **Prefer `--json`.** Parse the envelope `{ok,data,summary,breadcrumbs}` and errors `{ok:false,error:{code,message,retryable,hint}}`. Follow breadcrumbs.
3. **Auth first.** If calls fail with unauthorized/config errors, run `rstar doctor --json` and `rstar auth status --json`. Login: `rstar auth login --base-url https://PRACTICE.receptionstar.com TOKEN` (token from Settings > Your Account > API Keys).
4. **PHI is real.** Client list/show is health-related personal data. Do not paste full client payloads into public tickets, chat logs, or commit messages. Prefer ids + sparse `--fields` when summarizing to a human. Invoice show is P2 — prefer `--fields` or `--view summary`.
5. **Clinical bodies stay gated.** Clinical note bodies need explicit unlock and audit - never request `include_body` unless the user clearly needs the body and policy allows it. Clinical domain is not implemented in this slice.
6. **Writes are explicit.** MCP defaults to read-only; only use `rstar mcp --writes` when the user asked to change data and the PAT has write scopes. CLI leaf mutations (when present) need `--write`. Calendar/billing **writes** stay not implemented. Settings stays read-only (no closures/hours writes). Client writes go through MCP + catalog (or CLI with `--write` when wired).
7. **One practice per profile.** The API is practice-host scoped. `rstar identity practices` shows the active profile base URL - not a multi-tenant dump.
8. **MCP shares the catalog.** `rstar mcp` serves ADR domain gateways (`rstar_identity`, `rstar_clients`, `rstar_calendar`, `rstar_billing`, `rstar_settings`, `rstar_reports`, …) with `{action,params}` and in-band `describe`. It does not shell out to CLI subprocesses.

## Decision tree

```
Need ReceptionStar data or action?
├── Setup broken? → rstar doctor --json
├── Who am I? → rstar identity whoami --json
├── Find clients? → rstar clients list --search TERM --json
├── One client? → rstar clients show ID --json
├── Client callouts (staff notes)? → rstar clients callouts CLIENT_ID --json
├── One callout? → rstar clients callout CLIENT_ID CALLOUT_ID --json
├── Client significant dates? → rstar clients significant-dates CLIENT_ID --json
├── One significant date? → rstar clients significant-date CLIENT_ID DATE_ID --json
├── Session counters for a client? → rstar clients session-counters CLIENT_ID --json
├── One session counter? → rstar clients session-counter CLIENT_ID COUNTER_ID --json
├── Appointments? → rstar calendar list --from-date YYYY-MM-DD --json
├── One appointment? → rstar calendar show ID --json
├── Appointment types? → rstar calendar types --json
├── Invoices? → rstar billing invoices --json
├── One invoice? → rstar billing invoice ID --view summary --json
├── Payments? → rstar billing payments --from YYYY-MM-DD --to YYYY-MM-DD --json
├── One payment? → rstar billing payment ID --json
├── Credits? → rstar billing credits --json
├── One credit? → rstar billing credit ID --json
├── Tax types (invoice line rates)? → rstar billing tax-types --json
├── Tax calculation mode? → rstar billing tax-calculation --json
├── Unbilled? → rstar billing unbilled --json
├── Locations? → rstar settings locations --json
├── Practitioners? → rstar settings practitioners --json
├── Tax summary? → rstar reports tax-summary --from-date YYYY-MM-DD --to-date YYYY-MM-DD --json
├── Available reports? → rstar reports list --json
├── Long agent session? → rstar mcp (read-only) or rstar mcp --domains identity,clients,calendar,billing,settings,reports
└── Unknown command? → rstar commands --json | rstar help --agent
```

## MCP

```bash
claude mcp add rstar -- rstar mcp
claude mcp add rstar -- rstar mcp --domains identity,clients,calendar,billing,settings,reports
claude mcp add rstar -- rstar mcp --writes   # only when writes are required
```

Call tools as `{"action":"list","params":{"search":"ann"}}` (clients),
`{"action":"list","params":{"from_date":"2026-01-01"}}` (calendar),
`{"action":"list_tax_types","params":{}}` or `{"action":"show_tax_calculation"}` (billing),
`{"action":"list_locations","params":{}}` (settings), or
`{"action":"tax_summary","params":{"from_date":"2026-01-01","to_date":"2026-01-31"}}` (reports).
First call `{"action":"describe"}` on an unfamiliar tool.

## Install this skill

```bash
rstar skill install
# or
rstar skill show
```
