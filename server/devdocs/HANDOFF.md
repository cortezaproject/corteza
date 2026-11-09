# Codegen holdouts and related repositories

What the service codegen deliberately leaves hand-written, and the sibling
repositories around this one.

## Resources that stay hand-written

### Record service

Non-CRUD shape (bulk/patch). Stays hand-written. No path to codegen without redesigning the API.

### User service

Bespoke AC-vs-load order, validate-vs-AC order, lifecycle. Scaffold model applied (generated audit shell + `on<Op>` handlers in companion). Won't move to full generation.

### Attachment, settings, permissions controllers

Genuinely non-CRUD. No ops to generate. Stays hand-written.

### Module and page type structs

Relational/computed fields in the struct body make them ungeneratable. Would require modelling those fields as `store:false` attributes, which risks leaking into other gen layers.

---

## Related repositories

### Architecture overview

```
                        Polar.sh (billing events)
                               │ webhook
                               ▼
                        human-billing ──── Elestio API (provision / suspend / terminate VMs)
                               │ outbound webhook (optional)
                               ▼
                        Corteza Compose (billing records)

Corteza App Store UI ──── REST API ────► human-appstore-api (in-memory catalog from GitHub)

human-sre ────► builds + deploys human-billing + human-appstore-api to Elestio host

human-docs      docs for @Human Connections product (separate, no Corteza coupling)
corteza-docs    docs for Corteza platform (cortezaproject/corteza-docs, versioned)
```

`human-billing` and `human-appstore-api` are standalone Go services. Corteza is the consumer/destination, not the host. `human-sre` is the single deploy entry point for both.

---

## human-billing

### What it is

Middleware connecting Polar.sh (subscription billing) and Elestio (managed VM hosting). Ingests Polar webhook events, manages instance lifecycle (provision → suspend → terminate), enforces grace-period/past-due logic.

### Corteza integration

Outbound webhook only — optionally posts billing events to a Corteza Compose module as records. No inbound dependency on Corteza.

### Stack

Go, Chi, PostgreSQL (sqlx), Svix webhook verification. Deployed via `human-sre`.

### Status

Feature-complete MVP. No active gaps.

---

## human-appstore-api

### What it is

In-memory catalog service indexing Connections (third-party integrations) and their Operations. Backend for the Corteza App Store UI. Reads integration definitions from a GitHub repo (markdown), parses into a typed catalog, exposes over REST. GitHub webhook triggers debounced cache refresh on push.

### Corteza integration

Standalone — Corteza App Store UI consumes its API. No inbound Corteza dependency.

### Stack

Go, Chi, no database (memory-only). API key auth on all `/v1/*` endpoints. Deployed via `human-sre` on Elestio port 2281.

### Status

Feature-complete. Single release commit, stable.

---

## human-sre

### What it is

Single entry point for deploying the @Human Brain platform. No application code — just the glue (Docker Compose + Makefile) that ties `human-billing` and `human-appstore-api` together and ships them to production.

### Where it runs

Production is a single Elestio-managed VM. Both services run there as Docker containers alongside a shared PostgreSQL database. All config (API keys, DSNs, webhook secrets) lives in a `.env` file on the host.

### How to deploy

1. Make sure `.env` is up to date with the correct credentials (Polar.sh, Elestio, Corteza JWT).
2. Run `make deploy` — builds linux/amd64 images for both services, pushes them to the host, and restarts the stack.
3. For config-only changes (no code change): `make sync` rsyncs the `.env` and compose file and restarts without rebuilding.

---

## human-docs

### What it is

GitBook documentation site for the @Human Connections product — open-source integration/automation platform (Zapier alternative) with 50+ third-party connectors. Docs cover Actions, Queries, and Triggers per connector.

### Stack

Markdown, GitBook. `SUMMARY.md` drives navigation. Python validation scripts check links.

### Corteza integration

None. Separate product by the same company.

---

## corteza-docs

### What it is

Documentation source for Corteza platform, published at docs.cortezaproject.org. Multi-version site (2023.9.x → 2024.9.x) mirroring server release branches.

### Stack

AsciiDoc, Antora (site generator), Docker. `make changelog` runs a Node script to generate release notes.

### Structure

`src/modules/` — integrator-guide, end-user-guide, developer-guide, devops-guide. `drafts/` for unreleased content.

### Status

Changelog-driven release cycle. Feature branches in progress: `2024.9.x-discovery`, `2024.9.x-feature-user-hierarchy`.
