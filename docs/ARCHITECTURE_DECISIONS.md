# T-Aegis — Architecture Decision Records (ADRs)

This document records the foundational product, security, licensing, and infrastructure decisions governing **T-Aegis** for `t-aegis`.

### Status Legend
- **Accepted:** Locked strategic or technical direction established by project leadership.
- **Proposed:** Recommended engineering approach derived from repository audit; ready for Phase 1–4 execution.
- **Requiring Confirmation:** Involves legal, licensing, trademark, domain ownership, or GitHub organization choices that require explicit human approval before implementation.

---

## ADR-001: Self-Hosted, Open-Source-First Product Model

- **Status:** Accepted
- **Context:** The initial audit (`TAEGIS_CURRENT_SYSTEM_ARCHITECTURE.md`) revealed a sharp split: `t-aegis` is a self-hosted Rust/Go AI and agent gateway forked from `agentgateway/agentgateway`, whereas the public website marketed an unbuilt multi-tenant SaaS Cloud Console (`console.aegis.terraseptsolutions.com`) with Pro/Enterprise pricing tiers.
- **Decision:** T-Aegis is officially a **free, open-source, self-hosted AI and agent gateway** maintained under the stewardship of Erick Mwangi and TerraSept Solutions. All core capabilities (LLM/MCP/A2A routing, OIDC/JWT/API-key auth, CEL RBAC, guardrails, budgets, request logging, embedded operator UI, and Kubernetes controller) ship unrestricted in the open-source distribution.
- **Rationale:** Matches the actual strengths of the codebase, eliminates months of speculative SaaS control-plane construction, builds immediate developer trust, and lowers adoption barriers for students, researchers, independent developers, and self-hosting enterprises.
- **Consequences:**
  - Zero open-core feature gating or artificial paywalls.
  - Engineering focus goes 100% into binary reliability, secure defaults, Docker/Kubernetes packaging, and documentation quality.
  - All SaaS Cloud Console promises must be removed from the public website.

---

## ADR-002: Strict Separation of Public Website (`t-aegis.terraseptsolutions.com`) and Gateway (`t-aegis`)

- **Status:** Accepted
- **Context:** the public website (`Next.js 16.5.3`) has zero runtime API calls to `t-aegis` (`Rust/Go/Vite`), yet contained `/login`, `/signup`, and `/onboarding` routes pretending to provision workspaces against a hosted gateway.
- **Decision:** Keep the public website and `t-aegis` strictly decoupled in both build and runtime architecture:
  1. the public website is solely a public documentation, release, architecture, and community website.
  2. `t-aegis` is the downloadable, self-hosted software distribution.
- **Rationale:** Self-hosted infrastructure software should never depend on—or communicate with—its project's public marketing website. Decoupling allows the public website to be deployed as pure static HTML/CSS/JS at zero hosting cost while `t-aegis` runs inside private user networks.
- **Consequences:**
  - the public website carries zero user state, zero authentication cookies, and zero backend databases.
  - `/login`, `/signup`, mock `/onboarding`, and `NEXT_PUBLIC_CONSOLE_URL` will be removed from the public website in Phase 4.

---

## ADR-003: Embedded React UI (`ui/`) Retained Strictly as Single-Gateway Operator Interface

- **Status:** Accepted
- **Context:** `t-aegis` embeds a React 19 + Vite 8 + Ant Design 6 frontend (`ui/`, embedded into the Rust binary via `include_dir!` in `crates/agentgateway-app/src/lib.rs:13-16` and served by `crates/agentgateway/src/ui.rs:139-145`). It administers models, providers, MCP targets, routes, policies, virtual API keys, costs, budgets, and request logs for **one** gateway instance.
- **Decision:** Retain `ui/` inside the `t-aegis` binary as the **Built-in Gateway Operator UI**, explicitly scoped to operating an individual T-Aegis installation. Do not attempt to mutate `ui/` into a multi-tenant SaaS customer portal.
- **Rationale:** Compiling the operator UI directly into the Rust binary gives self-hosted users an immediate visual management and observability console with zero extra containers or Node.js runtime dependencies.
- **Consequences:**
  - `ui/` remains single-tenant/operator-scoped (no user registration, org hierarchy, or billing screens).
  - Remaining upstream `agentgateway` visual strings in `ui/src/pages/Shell.tsx` and `Login.tsx` will be updated to T-Aegis branding (with clear upstream attribution) in Phase 1/2.

---

## ADR-004: No Mandatory SaaS Identity, Cloud Console, or Billing System

- **Status:** Accepted
- **Context:** Neither repository contains user tables, organization/workspace schemas (`crates/agentgateway/src/config_store/*_migrations/*.sql`), password storage, or payment integrations. Meanwhile, the Rust data plane already supports rich *traffic* and *operator* authentication (`crates/agentgateway/src/http/{apikey,jwt,oauth,basicauth,ext_authz,require_authentication}.rs` and `http/oidc/`).
- **Decision:** Do not build a T-Aegis account system, central user database, Cloud Console, or billing backend. Operators secure their own gateway traffic and `/ui/` using T-Aegis's built-in local primitives (SHA-256 hashed API keys, `.htpasswd` Basic Auth, JWT verification, or their own OIDC provider such as Keycloak, Dex, Okta, or GitHub/Google OAuth).
- **Rationale:** Preserves full user sovereignty, avoids storing sensitive user credentials on T-Aegis-operated servers, and eliminates recurring SaaS database/compute costs.
- **Consequences:**
  - Zero user telemetry, phone-home license checks, or mandatory sign-ups.
  - Documentation must clearly distinguish **gateway traffic authentication** (authenticating agents/callers to the user's gateway) from **operator UI authentication** (protecting `/ui/` and `/api/*`).

---

## ADR-005: Standalone Native Binary as Default Primary Distribution

- **Status:** Accepted
- **Context:** `crates/agentgateway-app` compiles into a single self-contained native executable (`[[bin]] name = "t-aegis"` in `crates/agentgateway-app/Cargo.toml:9`) bundling the data plane, Admin API, SQLite driver, and embedded Web UI assets. Currently, Dockerfiles (`Dockerfile:91`, `Dockerfile.windows:39`, `Dockerfile.s390x:132`) and `.github/workflows/release.yml:398-401` are broken because they still reference `agentgateway`.
- **Decision:** Make the **standalone native `t-aegis` binary** (followed closely by the official Docker image and Docker Compose setup) the primary installation path, and align all Dockerfiles, `Tiltfile`, and `release.yml` artifact steps around `t-aegis`—while keeping internal Rust crate names (`crates/agentgateway*`) and Go module paths (`github.com/agentgateway/agentgateway`) unchanged.
- **Rationale:** A single native binary achieves the fastest "Download → Configure → Start → Test" experience on Linux, macOS, and Windows without requiring Docker or Kubernetes, while keeping internal crate/module paths aligned with upstream avoids catastrophic Git merge conflicts during future upstream syncs.
- **Consequences:**
  - `Dockerfile*`, `Tiltfile`, and `release.yml` must be updated in Phase 2 to package `t-aegis` (with an optional `/app/agentgateway` container symlink for compatibility).
  - First-time users never need Kubernetes or Go installed to run T-Aegis.

---

## ADR-006: SQLite (WAL) as Default Local Persistence, PostgreSQL Optional

- **Status:** Accepted
- **Context:** `crates/agentgateway/src/database.rs` already implements a unified `DatabasePool` supporting both **SQLite** (`SqliteJournalMode::Wal`, `SqliteSynchronous::Normal`, `create_if_missing(true)`) and **PostgreSQL** (`PgPool`), powering `config_store`, `budget_usage`, and `request_logs`. Zero-argument startup (`crates/agentgateway-app/src/lib.rs:308-314`) already defaults to `sqlite://<config_dir>/data.db`.
- **Decision:** Standardize on **embedded SQLite (WAL mode)** as the default out-of-the-box persistence engine for standalone binary and single-node Docker deployments, with **PostgreSQL** positioned as the supported optional backend for multi-replica or high-concurrency deployments (`storage.mode: hybrid`, `maxConnections >= 2`).
- **Rationale:** SQLite requires zero external daemons, persists UI changes/API keys/budgets/request logs reliably on a single host, and is already compiled and optimized (`[profile.dev.package.libsqlite3-sys] opt-level = 1` in `Cargo.toml:300`).
- **Consequences:**
  - Docker documentation and `docker-compose.yml` must mount a persistent volume at `/config` so `config.yaml` and `data.db` survive container restarts.
  - Backup and upgrade documentation must cover SQLite WAL backup semantics alongside `pg_dump`.

---

## ADR-007: Loopback-By-Default Security Boundary for Operator UI & Admin API

- **Status:** Proposed (P0 Security Requirement for Phase 1)
- **Context:** Inspection of `crates/agentgateway/src/types/local.rs:60-75,1246-1249,4217-4223` and `crates/agentgateway/src/ui.rs:277` uncovered a critical default exposure:
  1. `ADMIN_ADDR` defaults to `localhost:15000` (`config.rs:402`), where `authorize_route` does **not** enforce authentication.
  2. However, zero-config standalone startup (`default_standalone_config`) creates `gateways.default` on port `4000` with `bind_address: None` (which binds **`0.0.0.0:4000` / `[::]:4000`**) and attaches **`ui.gateways: "default"`** with **no `requireAuthentication`**! This exposes the privileged Operator UI and `/api/*` write/shutdown endpoints to untrusted networks on first run.
- **Decision:** Enforce a strict **loopback-by-default (`127.0.0.1` / `::1`) security boundary** for any unauthenticated management or Operator UI surface:
  1. `default_standalone_config` must bind `127.0.0.1` by default (or serve `/ui/` only via loopback `ADMIN_ADDR` unless explicit authentication is configured).
  2. Binding `/ui/` or `/api/*` to a non-loopback interface (`0.0.0.0` / `::`) without `ui.policies.requireAuthentication` (`oidc`, `basicAuth`, `jwtAuth`, or `apiKey`) must be blocked by default or require an explicit `--allow-insecure-admin` / unsafe override with a high-visibility startup warning.
  3. Docker Compose port publishing for admin interfaces must bind `127.0.0.1:15000:15000` rather than `0.0.0.0:15000:15000`.
- **Rationale:** Directly upholds Charter Principle 9 (*"Security must never be sacrificed to make deployment appear easier"*). A developer running `./t-aegis` on coffee-shop Wi-Fi or a cloud VM must never inadvertently expose unauthenticated config write and prompt-log read endpoints to the network.
- **Consequences:**
  - Remote access to `/ui/` requires either SSH port-forwarding (`ssh -L 15000:127.0.0.1:15000`), a private VPN/mesh (e.g., WireGuard/Tailscale/NetBird), or configuring explicit authentication (`oidc` / `basicAuth`) before binding a non-loopback address.
  - Existing E2E/container scripts expecting `0.0.0.0:4000/ui` without auth will need explicit `bindAddress` or auth settings in test fixtures.

---

## ADR-008: Kubernetes Controller and Helm Charts Retained as Optional Advanced Mode

- **Status:** Accepted
- **Context:** `controller/` contains a complete Go 1.27 Kubernetes Gateway API + `agentgateway.dev/v1alpha1` CRD controller pushing delta xDS v3 over gRPC (`:9978`), along with three Helm charts (`agentgateway-crds`, `agentgateway`, `agentgateway-standalone`).
- **Decision:** Retain and maintain the Go Kubernetes controller, CRDs, and Helm charts as an **optional, medium-priority advanced deployment tier**—never as a prerequisite for standard T-Aegis usage. Keep CRD group names (`agentgateway.dev/v1alpha1`) intact for ecosystem and upstream compatibility while updating default container image references in Helm `values.yaml`.
- **Rationale:** Preserves enterprise/Kubernetes value already working in the codebase without imposing Kubernetes complexity on standalone or Docker Compose users, and avoids breaking CRD schema compatibility with upstream tools and examples.
- **Consequences:**
  - Documentation must lead with Standalone Binary and Docker Compose first, placing Kubernetes/Helm under Advanced Deployment Guides.
  - Go controller tests (`go test -race ./...`) and Helm chart tests remain part of CI release gates.

---

## ADR-009: GitHub, Standard GitHub-Hosted Runners, and GHCR as Primary Platform

- **Status:** Accepted (Runner Migration Proposed for Phase 1; GHCR Namespace Requiring Confirmation)
- **Context:** Upstream workflows (`.github/workflows/pull_request.yml` and `release.yml`) depend on paid third-party `blacksmith-*` runners (`blacksmith-8vcpu-ubuntu-2404`, `blacksmith-8vcpu-ubuntu-2404-arm`, `blacksmith-4vcpu-ubuntu-2404`), and image references vary across `ghcr.io/t-aegis/t-aegis` (`Makefile:3-4`), `ghcr.io/${{ github.repository_owner }}/agentgateway` (`release.yml:41`), and `cr.agentgateway.dev/*` (`controller/api/settings/settings.go:196`).
- **Decision:** Use **GitHub** (`rickmwas/t-aegis`) for source code, issues, advisories, and binary releases; **standard free GitHub-hosted runners** (`ubuntu-24.04`, `ubuntu-24.04-arm`, `macos-15`, `windows-2025`) for CI/CD; and **GitHub Container Registry (GHCR)** for public OCI container images and Helm charts.
- **Rationale:** Achieves $0 recurring CI/CD and artifact distribution cost for public open-source repositories while keeping code, advisories, binaries, checksums, and container packages in one auditable place.
- **Consequences:**
  - All `blacksmith-*` runner labels in `.github/workflows/*.yml` must be replaced with standard GitHub-hosted runner labels in Phase 1/2.
  - **Requiring Confirmation:** Erick Mwangi must confirm whether releases stay under `ghcr.io/rickmwas/...` or move to a dedicated GitHub Organization `ghcr.io/t-aegis/...` before Phase 2 hardcodes Helm `values.yaml` defaults.

---

## ADR-010: Static Export (`output: 'export'`) and Cloudflare Pages for Public Website

- **Status:** Proposed (Domain Choice Requiring Confirmation)
- **Context:** the public website uses zero dynamic server features (`cookies()`, `headers()`, API routes, `next/image`) and already implements `generateStaticParams()` in `app/docs/[...slug]/page.tsx`. Its only barrier to static export is `cacheComponents: true` and `partialPrefetching: true` in `next.config.ts:5-6`, which Next.js 16 documentation (`node_modules/next/dist/docs/app/guides/static-exports.md:318-323`) explicitly marks incompatible with `output: 'export'`.
- **Decision:** Disable `cacheComponents` and `partialPrefetching`, configure `output: 'export'` in `the public website Next.js config`, and deploy the generated static `out/` bundle to **Cloudflare Pages**.
- **Rationale:** Eliminates any need for a Node.js server or paid compute tier, runs at $0 recurring hosting cost within Cloudflare Pages' static site limits, and provides fast global CDN delivery for documentation.
- **Consequences:**
  - Future website additions (such as docs search) must use client-side static indexes (e.g., Pagefind or static JSON) rather than server-side Node API routes.
  - **Requiring Confirmation:** Confirm canonical production domain (`t-aegis.terraseptsolutions.com`, `aegis.terraseptsolutions.com`, or `t-aegis.dev`) to unify `lib/config.ts`, `.env.example`, `sitemap.ts`, and `robots.ts`.

---

## ADR-011: Zero Mandatory Hosted Infrastructure Dependencies

- **Status:** Accepted
- **Context:** T-Aegis targets a $0 recurring public infrastructure budget while allowing optional developer-hosted demonstrations (such as a temporary gateway demo on local hardware exposed via Cloudflare Tunnel).
- **Decision:** No part of installing, configuring, updating, authenticating, or operating a user's T-Aegis gateway may ever depend on T-Aegis-hosted servers, developer hardware, or Cloudflare Tunnels. Optional demo environments must be strictly ephemeral, clearly labeled as non-production demos with no uptime SLA, and protected by verified authentication before any public tunnel exposure.
- **Rationale:** Guarantees that even if T-Aegis's public website or a maintainer's demo machine is offline, every user's self-hosted T-Aegis deployment continues operating with zero degradation.
- **Consequences:**
  - Model pricing refreshes (`POST /api/costs/refresh-base` / `catalog/model-catalog.json`) work offline from the bundled catalog (`catalog/model-catalog.json`) unless manually triggered by the operator.
  - JSON Schema comments (`$schema=...`) are editor hints only and never block offline gateway startup.

---

## ADR-012: Upstream Apache-2.0 License Restoration, Attribution & Governance Separation

- **Status:** **Requiring Confirmation (Human & Legal Review Required Before Phase 0 Merge / Any Release)**
- **Context:**
  1. Commit `4e8d7957` deleted Apache License 2.0 Subsections `4(a)–4(d)` from root [`LICENSE`](../LICENSE).
  2. Root [`CHARTER.md`](../CHARTER.md), [`SECURITY.md`](../SECURITY.md), [`CODE_OF_CONDUCT.md`](../CODE_OF_CONDUCT.md), and [`CODEOWNERS`](../CODEOWNERS) still assert Linux Foundation (`LF Projects, LLC`) Series governance, LF trademark ownership, and LF EU CRA stewardship.
  3. the public website currently has no `LICENSE` file.
- **Decision (Proposed for Confirmation):**
  1. Restore `t-aegis/LICENSE` verbatim to the canonical, unmodified Apache License, Version 2.0 text from `upstream/main` (`a2b0f71a`), preserving existing Solo.io appendix text and all file-level copyright headers (`Istio`, `Sean McArthur` in `crates/pool/LICENSE`, `cel-rust`, `htpasswd-verify`).
  2. Add a root `t-aegis/NOTICE` file clearly attributing `agentgateway` (`https://github.com/agentgateway/agentgateway`) and detailing T-Aegis modifications by Erick Mwangi / TerraSept Solutions.
  3. Update root governance files (`SECURITY.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `CODEOWNERS`) to reflect T-Aegis stewardship without claiming Linux Foundation or LF Projects affiliation, and archive or clearly annotate inherited `CHARTER.md`.
  4. Adopt Apache License 2.0 (or Maintainer-selected open-source license) for the public website, reserving T-Aegis and TerraSept Solutions trademarks under standard Apache-2.0 Section 6 principles.
- **Rationale:** Required for strict compliance with Apache License 2.0 Section 4 redistribution rules, honest representation of project governance, and legal clarity for contributors and adopters.
- **Consequences:**
  - Blocks all binary/image releases (`Phase 5`) until confirmed and executed in `Phase 0`.
