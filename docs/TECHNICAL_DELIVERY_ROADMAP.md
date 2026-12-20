# T-Aegis — Technical Delivery Roadmap & Engineering Strategy

**Status:** Baseline Engineering Strategy (Documentation-Only Foundation Phase)  
**Verified Against:**
- `t-aegis` (`c:\Users\rickm\Downloads\agentgateway`): local `main` @ `c8c90454` (diverged from `origin/main` @ `705cb442`, forked from `upstream/main` @ `a2b0f71a`)
- Public website: `https://t-aegis.terraseptsolutions.com`

---

## 1. Verified Current Architecture & Git State

### 1.1 Git State & Repository Health

| Repository | Branch | Local HEAD | `origin/main` | Upstream Base | Working Tree Status |
| --- | --- | --- | --- | --- | --- |
| **`t-aegis`** | `main` | `c8c90454` (`docs: refactor README for t-aegis`) | `705cb442` (Dependabot Cargo bump PR #1 `6ce46578`) | `a2b0f71a` (`agentgateway/agentgateway`) | Untracked audit/foundation docs only; **local `main` is 1 commit ahead and 2 commits behind `origin/main`** (diverged at `4e8d7957`) |
| **the public website** | `main` | `583fd8e` (`feat(redesign): enterprise SaaS redesign...`) | `583fd8e` | None (greenfield Next.js 16 repo) | Clean |

### 1.2 Verified Component Inventory

1. **Rust Data-Plane Gateway (`crates/agentgateway-app`, `crates/agentgateway`):**
   - Binary target renamed to `[[bin]] name = "t-aegis"` in `crates/agentgateway-app/Cargo.toml:9`.
   - Zero-argument standalone startup (`crates/agentgateway-app/src/lib.rs:193-204,297-315`) auto-creates `$XDG_CONFIG_HOME/agentgateway/config.yaml` (or `%USERPROFILE%\.config\agentgateway\config.yaml` on Windows; `/config/config.yaml` if `/config` is writable) backed by `sqlite://<dir>/data.db` via `default_standalone_config` (`crates/agentgateway/src/types/local.rs:60-76`).
   - Persistence (`crates/agentgateway/src/database.rs`): SQLx pool supporting **SQLite (WAL mode)** and **PostgreSQL**, storing `agw_config_meta`, `agw_config_resources` (17 resource kinds), `budget_usage`, `request_logs`, and `request_log_payloads`.
   - Default management ports (`crates/agentgateway/src/config.rs:396-418`): `ADMIN_ADDR=localhost:15000`, `STATS_ADDR=0.0.0.0:15020`, `READINESS_ADDR=0.0.0.0:15021`.
   - Embedded UI assets (`crates/agentgateway-app/build.rs`, `src/lib.rs:12-16`): embeds `ui/dist` at compile time when `ui/dist/index.html` exists or `--features ui` is enabled.
2. **Built-in Gateway Operator UI (`ui/`):**
   - React `19.3.1` + Vite `8.4.4` + TanStack Router/Query + Ant Design `6.7.4` (`pnpm@12.29.0`, Node `26.15.0` in `ui/.nvmrc`).
   - Single-gateway operator console communicating with `/api/*` and `/config_dump`. Only `ui/package.json` and `ui/index.html` were rebranded; `ui/src/pages/Shell.tsx` and `Login.tsx` still display `agentgateway` logos and links.
3. **Go Kubernetes Controller & CLI (`controller/`):**
   - Go `1.27.1` (`go.mod`). Controller entry point `controller/cmd/agentgateway/main.go` (`Use: "t-aegis"`), CLI `controller/cmd/agctl/main.go` (`Use: "agctl"`).
   - Watches Kubernetes Gateway API + 4 `agentgateway.dev/v1alpha1` CRDs (`AgentgatewayBackend`, `AgentgatewayModel`, `AgentgatewayParameters`, `AgentgatewayPolicy`), serves gRPC xDS v3 on port `9978` with Kubernetes `TokenReview` JWT auth.
   - Helm charts (`controller/install/helm/`): `agentgateway-crds`, `agentgateway` (controller), and `agentgateway-standalone` (proxy-only).
4. **Existing Test Suite Inventory (Inventoried, NOT Executed in This Phase):**
   - **Rust:** `66` test files across `crates/` (unit, integration, SQLite/Postgres store tests, Divan/Criterion benchmarks).
   - **Go:** `184` `*_test.go` files across `controller/` (translator, plugins, deployer, Helm tests).
   - **UI:** `16` test files in `ui/tests/` (Playwright E2E + visual regression harness).
   - *Runtime pass/fail status is currently **UNKNOWN** until executed in Phase 1.*
5. **Public Website (`t-aegis.terraseptsolutions.com`):**
   - Next.js `16.5.3` + React `19.3.1` + Tailwind CSS `4.3.3`. Zero API routes, zero backend calls.
   - Contains dead links to `https://console.aegis.terraseptsolutions.com` (`/login`, `/signup`, `Nav.tsx`, `app/page.tsx`, `app/pricing/page.tsx`), a client-side fake key generator at `/onboarding`, conflicting domain defaults across `README.md` / `.env.example` / `lib/config.ts`, 4 `[TODO]` markers in `lib/docs.ts`, and an unused `components/ui/pricing-section.tsx`.

---

## 2. Target Architecture (Open-Source, Self-Hosted First)

```mermaid
flowchart LR
  subgraph PublicInfra["Zero-Cost Public Distribution & Docs"]
    GH["GitHub (rickmwas/t-aegis)\nSource, Issues, Releases,\nChecksums, GHCR Images"]
    CF["Cloudflare Pages\nStatic Website & Docs\n(Docs, Quickstart, Releases)"]
  end

  subgraph UserEnv["User-Controlled Self-Hosted Environment (Laptop / VPS / Docker / K8s)"]
    Bin["t-aegis Native Binary / Container\n(Rust Data Plane + Embedded Operator UI)"]
    SQLite[("SQLite WAL (Default)\ndata.db — Config, Budgets, Logs")]
    PG[("PostgreSQL (Optional)\nMulti-replica Persistence")]
    LoopUI["Private Operator UI & Admin API\n127.0.0.1:15000 or Auth-Gated Listener"]
    K8sCtrl["Optional Go Controller (:9978 xDS)\n+ Helm & Gateway API CRDs"]
  end

  subgraph External["User-Configured Upstreams"]
    Providers["LLM Providers / Local Ollama"]
    MCPTools["MCP Servers & A2A Agents"]
    UserIdP["Optional User OIDC / JWT IdP"]
    OTLP["Optional OTLP / Prometheus"]
  end

  CF -. "Docs & Download Links" .-> GH
  GH == "Download Binary / Pull Image" ==> Bin
  Bin --> SQLite
  Bin -. "Optional" .-> PG
  LoopUI --> Bin
  K8sCtrl -. "Optional K8s xDS v3" .-> Bin
  Bin --> Providers
  Bin --> MCPTools
  Bin -.-> UserIdP
  Bin -.-> OTLP
```

### Deployment Priority Matrix

| Tier | Deployment Target | Persistence | Intended Audience | Priority |
| --- | --- | --- | --- | --- |
| **1 (Default)** | Standalone native binary (`t-aegis`) | Embedded SQLite (WAL) | Developers, students, researchers, local/single-VM setups | **Highest** |
| **2** | Docker single container + volume (`/config`) | Embedded SQLite (WAL) | Portable server/VPS deployments | **High** |
| **3** | Docker Compose (`docker-compose.yml`) | SQLite (default) or optional PostgreSQL profile | Self-hosted teams wanting declarative server startup | **High** |
| **4** | Kubernetes Standalone Helm chart | ConfigMap (`readonly`) or external PostgreSQL | K8s users wanting a single proxy deployment without CRDs | **Medium** |
| **5** | Kubernetes Controller + CRDs + Helm | Kubernetes etcd + optional external DB/OTLP | Platform teams using Kubernetes Gateway API at scale | **Medium** |

---

## 3. Priority-Ranked Engineering Backlog

### P0 — Critical Blockers (Must Resolve Before Any Public Release)

| ID | Area | Issue & Code Evidence | Required Resolution |
| --- | --- | --- | --- |
| **P0-1** | **Licensing** | [`LICENSE`](../LICENSE) lines 88–91 had Apache 2.0 Section `4(a)–4(d)` redistribution clauses deleted in commit `4e8d7957`. | Restore verbatim canonical Apache License 2.0 text from `upstream/main` (`a2b0f71a`); add root `NOTICE` attributing `agentgateway`, Solo.io, Istio, and MIT/Apache sub-crates. |
| **P0-2** | **Governance** | [`CHARTER.md`](../CHARTER.md), [`SECURITY.md`](../SECURITY.md#L11-L16), [`CODE_OF_CONDUCT.md`](../CODE_OF_CONDUCT.md), and [`CODEOWNERS`](../CODEOWNERS) claim Linux Foundation (`LF Projects, LLC`) Series status, LF EU CRA stewardship, and `@agentgateway/*` teams. | Update root governance files so T-Aegis makes zero false Linux Foundation affiliation claims and routes security advisories to `rickmwas/t-aegis` (with upstream coordination). |
| **P0-3** | **Security (Default Exposure)** | `default_standalone_config` (`crates/agentgateway/src/types/local.rs:60-75`) mounts `ui.gateways: "default"` on port `4000` with `bind_address: None` (`local.rs:1247,4217`), binding **`0.0.0.0:4000` / `[::]:4000` with zero authentication**, while `authorize_route` (`crates/agentgateway/src/ui.rs:277`) enforces no auth on `/api/*`. Anyone on the network gets full config write, log payload read, and `/quitquitquit` access on first run! | Bind the default standalone UI/admin surface strictly to loopback (`127.0.0.1` / `::1`) by default—either by setting `bindAddress: 127.0.0.1` in `default_standalone_config` or serving the unauthenticated UI only on loopback `ADMIN_ADDR` (`127.0.0.1:15000`) unless explicit `ui.policies.requireAuthentication` is configured. |
| **P0-4** | **Build / Docker / Release** | `crates/agentgateway-app/Cargo.toml:9` builds binary `t-aegis`, whereas [`Dockerfile:91-93,107,112`](../Dockerfile#L91-L112), [`Dockerfile.s390x:132`](../Dockerfile.s390x#L132), [`Dockerfile.windows:39`](../Dockerfile.windows#L39), [`Tiltfile:132`](../Tiltfile#L132), and [`.github/workflows/release.yml:398-401,455-461`](../.github/workflows/release.yml#L398-L461) copy and execute `agentgateway` / `agentgateway.exe`. All container and release builds currently fail. | Align binary output paths, OCI `ENTRYPOINT`s, OCI labels, `Tiltfile`, and `release.yml` artifact steps consistently around `t-aegis` (optionally providing an `/app/agentgateway` symlink in containers for drop-in backward compatibility). |
| **P0-5** | **CI / Free Runners** | [`.github/workflows/pull_request.yml:36,96,174,204`](../.github/workflows/pull_request.yml#L36) and [`release.yml:82-84`](../.github/workflows/release.yml#L82-L84) target paid third-party `blacksmith-8vcpu-ubuntu-2404*` and `blacksmith-4vcpu-ubuntu-2404` runners not available on `rickmwas/t-aegis`. Workflows will stall/fail on GitHub's free tier. | Migrate all GitHub Actions `runs-on` targets to standard free public-repository GitHub-hosted runners (`ubuntu-24.04`, `ubuntu-24.04-arm`, `macos-15`, `windows-2025`). |
| **P0-6** | **Git Hygiene** | Local `main` (`c8c90454`) and `origin/main` (`705cb442`) have diverged since `4e8d7957`. | Reconcile local `main` with `origin/main` cleanly (fast-forward/rebase) before starting Phase 1 code commits so Dependabot updates are not overwritten. |
| **P0-7** | **Website Misrepresentation** | the public website routes users to dead `https://console.aegis.terraseptsolutions.com` links (`/login`, `/signup`, `Nav.tsx`, `/pricing`, `/`) and serves a fake API-key onboarding form (`/onboarding`) asking for `"PROVIDER API KEY (ENCRYPTED AT REST)"`. | Remove `/login`, `/signup`, `/onboarding`, SaaS pricing tiers, and `CONSOLE_URL` CTAs; replace with honest open-source installation and GitHub release CTAs. |

### P1 — Required for a Usable, Trustworthy Initial Open-Source Release (`v0.1.0`)

- **P1-1 (Config Directory & Env Naming Consistency):** Standalone default config directory still resolves to `~/.config/agentgateway/config.yaml` (`crates/agentgateway-app/src/lib.rs:245`) and checks `AGENTGATEWAY_ENV=container` (`lib.rs:280`). Document clearly or transition cleanly to `t-aegis` with fallback support so users know where `config.yaml` and `data.db` live.
- **P1-2 (Security Hardening of Operational Ports & Files):**
  - Review wildcard defaults for `STATS_ADDR` (`0.0.0.0:15020`) and `READINESS_ADDR` (`0.0.0.0:15021`) in `crates/agentgateway/src/config.rs:410,417`: bind `127.0.0.1` in local standalone mode while preserving `0.0.0.0` in container/K8s environments (`AGENTGATEWAY_ENV=container` / `KUBERNETES_SERVICE_HOST`).
  - Enforce `0600` / `0700` Unix file permissions when `ensure_default_config_file` creates `config.yaml` and `data.db` (which may hold hashed keys, session secrets, or logged prompt payloads).
  - Verify `ser_redact` coverage (`crates/agentgateway/src/database.rs:14`, `http/apikey.rs:64`) and document that `request_log_payloads` stores full prompts/completions only when payload logging is explicitly enabled.
  - Refuse or loudly warn if an operator binds an unauthenticated `ui` gateway to `0.0.0.0` / `::`.
- **P1-3 (Docker Compose & Turnkey Self-Hosting Blueprints):** Provide a root `docker-compose.yml` (default SQLite volume at `/config`, loopback-bound admin port `127.0.0.1:15000:15000`, plus an optional `--profile postgres` with `postgres:17-alpine`) and `.env.example`.
- **P1-4 (Registry & Helm Image Alignment):** Update `release.yml`, `controller/Makefile`, `controller/api/settings/settings.go:196`, and `controller/install/helm/{agentgateway,agentgateway-standalone}/values.yaml` so published images (`ghcr.io/rickmwas/t-aegis` or `ghcr.io/t-aegis/*`) match what Helm charts and the controller deploy.
- **P1-5 (Website Static Export & Cloudflare Pages Compatibility):** Disable `cacheComponents` and `partialPrefetching`, enable `output: 'export'` in `the public website Next.js config`, add an explicit `LICENSE` to the public website, unify canonical domain variables (`lib/config.ts`, `.env.example`, `app/sitemap.ts`, `app/robots.ts`), and eliminate all `[TODO]` strings in `lib/docs.ts`.
- **P1-6 (Core Verification & Smoke Test Suite):** Execute and pass Rust unit/integration tests, SQLite & Postgres migrations, Go controller tests, UI build + Playwright E2E tests, and container startup smoke tests.

### P2 — Usability, Branding Polish & Operational Maturity

- **P2-1 (Operator UI Branding Alignment):** Update `ui/src/pages/Shell.tsx`, `ui/src/pages/Login.tsx`, and `ui/public/` logos/links from `agentgateway` to `T-Aegis` (with subtle "Powered by / Based on agentgateway" attribution in the About/Settings view).
- **P2-2 (CLI Naming Decision for `agctl`):** Decide whether `agctl` keeps its name for upstream compatibility or builds as `taegisctl` / `agctl` alias, and update `DEVELOPMENT.md` commands.
- **P2-3 (Backup, Restore & Upgrade Runbooks):** Document online SQLite WAL backup (`sqlite3 data.db ".backup backup.db"`), `pg_dump` procedures, `t-aegis migrate -f config.yaml`, and version rollback steps.
- **P2-4 (Dependency License Auditing Across Go & Node):** Extend CI license checks beyond Rust `cargo deny` (`deny.toml`) to cover Go modules (`go-licenses`) and Node packages (`pnpm licenses list`).
- **P2-5 (Package Manager / Installer Scripts):** Shell (`install.sh`) and PowerShell (`install.ps1`) scripts that verify SHA-256 checksums from GitHub Releases.

### P3 — Future Enhancements

- **P3-1:** Dedicated A2A visualization/inspection views in the embedded Operator UI (`ui/` currently only exposes A2A as a traffic policy label).
- **P3-2:** Homebrew tap / Winget / Scoop community packages.
- **P3-3:** Curated example library for local open-weights inference (Ollama, vLLM, llama.cpp) + MCP tool sandboxing.
- **P3-4:** Regular upstream `agentgateway` merge/rebase cadence and upstream PR contribution workflow.

---

## 4. Security Architecture Review & Mandatory Guardrails

| Security Surface | Verified Current State | Required Posture for T-Aegis |
| --- | --- | --- |
| **Admin API (`ADMIN_ADDR`)** | Defaults to `localhost:15000` (`config.rs:402`). `authorize_route` (`ui.rs:277`) attaches CEL `agentgateway.user` context **without rejecting unauthenticated callers**. CORS allows `localhost:3000` and `localhost:19000` with credentials (`admin.rs:219-247`). | Keep `ADMIN_ADDR` bound strictly to `127.0.0.1` / `::1`. Never expose port `15000` directly in Docker port mappings (`-p 15000:15000` binds `0.0.0.0` in Docker—docs and Compose must use `127.0.0.1:15000:15000`!). |
| **Default Standalone Gateway UI** | `default_standalone_config` (`local.rs:60-75`) attaches `ui` to `gateways.default` (`0.0.0.0:4000`) **unauthenticated** (**P0-3**). | Default standalone `bindAddress` must be `127.0.0.1` (or UI detached from wildcard gateway unless `ui.policies.requireAuthentication` is non-empty). |
| **Remote / Tunnel Access (e.g. Cloudflare Tunnel)** | No built-in guard stops an operator from pointing `cloudflared` at an unauthenticated UI listener. | **Strict Rule:** Never expose `/ui/` or `/api/*` through Cloudflare Tunnel, Tailscale Funnel, or a public reverse proxy unless `ui.policies.requireAuthentication` (`oidc` or `basicAuth`) **or** edge Zero-Trust Access authentication is verified active. |
| **Gateway Traffic Auth & API Keys** | Implemented in `crates/agentgateway/src/http/`: `apikey.rs` hashes keys with SHA-256 and compares in constant time (`subtle::ConstantTimeEq`), returning generated plaintext keys only once (`config_store.rs:226-230`). **Note:** `apikey::Mode` defaults to `Optional` (`apikey.rs:41`). | Document prominently that `apiKey.mode` defaults to `Optional` and must be set to `Strict` (or paired with `requireAuthentication: [apiKey]`) to block unauthenticated traffic. |
| **OIDC & Session Secrets** | Supports file-mounted secrets (`/var/run/secrets/agentgateway/oidc-cookie-key` and `session-key`) or managed `session.key` in `config_store`. | Ensure auto-generated local secret files/DB files enforce `0600` permissions; require explicit mounted secrets in multi-replica Kubernetes deployments. |
| **Container & Kubernetes RBAC** | `Dockerfile` uses `cgr.dev/chainguard/glibc-dynamic`; controller deployer runs proxy pods as UID `10101` with `readOnlyRootFilesystem: true`. Controller `agentgateway-<ns>-deployer` ClusterRole has cluster-wide CRUD on `secrets` and `deployments` (`controller/install/helm/agentgateway/templates/role.yaml`). | Preserve non-root `10101` + read-only rootfs in all Dockerfiles; document namespace-scoped vs cluster-scoped RBAC implications for Kubernetes operators. |

---

## 5. Installation, Operations & Testing Strategy

### 5.1 Target Default User Journey (Under 3 Minutes, Zero Accounts)

1. **Download:** Grab the prebuilt `t-aegis` archive (Linux `amd64`/`arm64`, macOS `arm64`, Windows `amd64`) + `SHA256SUMS` from GitHub Releases—or run `docker compose up -d`.
2. **Start:** Run `./t-aegis`. On first run, it creates `~/.config/t-aegis/config.yaml` (or `~/.config/agentgateway/config.yaml` until P1-1 migration) and local SQLite `data.db`, binding the private operator interface strictly to `http://127.0.0.1:4000/ui/` (or `127.0.0.1:15000/ui/`).
3. **Configure:** Open the local Operator UI in a browser, add an upstream LLM provider (e.g., OpenAI, Anthropic, Gemini, or local Ollama) or MCP server, and create a `Strict` virtual API key or budget policy.
4. **Verify:** Send a standard `curl http://127.0.0.1:4000/v1/chat/completions` request and inspect the live trace, token count, and cost in `/ui/llm/logs`.

### 5.2 Resource Requirements, Backup & Upgrade Baseline

- **Resource Footprint (Standalone + SQLite):** Suitable for laptops, Raspberry Pi / ARM64 SBCs, or small 1 vCPU / 512 MB–1 GB RAM Linux VMs (Rust data plane + embedded static UI + SQLite WAL). Kubernetes controller + proxy deployments should budget >= 256–512 MiB RAM per component.
- **Backup & Restoration:**
  - *SQLite (`hybrid` / default standalone):* Back up both `config.yaml` and `data.db` (using SQLite `.backup` or stopping the process to capture `-wal`/`-shm` cleanly).
  - *PostgreSQL:* Standard `pg_dump` / point-in-time recovery alongside base `config.yaml`.
- **Upgrade & Rollback:**
  - Run `t-aegis migrate -f config.yaml` and `t-aegis --validate-only -f config.yaml` before swapping binaries/images.
  - Because SQLx migrations (`0001`–`0003`) run forward automatically on startup, **always snapshot `data.db` / Postgres before upgrading minor/major versions** so binary + DB rollback remains atomic.

### 5.3 Release Gate Test Matrix

No release tag may be cut unless all of the following pass in CI:
1. **Rust Workspace:** `cargo fmt --check`, `cargo clippy --all-targets`, `cargo deny check licenses`, `cargo test --tests --examples` (exercising both SQLite and `postgres:17-alpine` migrations).
2. **Go Controller & CLI:** `go test -race ./...` across translator, CRD validation, deployer, and Helm chart rendering tests.
3. **Operator UI:** `pnpm install --frozen-lockfile`, `pnpm lint`, `pnpm build`, and Playwright `pnpm test:e2e`.
4. **Artifact & Security Smoke Test:** Build the production `t-aegis` binary and Docker image (`--features ui`), verify `t-aegis --version` prints non-`unknown` version metadata, boot with default standalone config, assert `/ui/` responds on `127.0.0.1`, assert unauthenticated admin endpoints are **not** bound to `0.0.0.0` without explicit opt-in, and verify basic LLM/HTTP route proxying and `Strict` API-key rejection (`401`).

---

## 6. Public Website (`t-aegis.terraseptsolutions.com`) Transformation Strategy

### 6.1 Static Hosting & Cloudflare Pages Compatibility Verdict

**Verified against `the public website Next.js config` and `node_modules/next/dist/docs/app/guides/static-exports.md:318-323`:**
- **Structural compatibility:** **HIGH.** the public website has zero API route handlers, zero `cookies()`/`headers()`/server actions, zero `next/image` calls requiring a server loader, and `app/docs/[...slug]/page.tsx` already implements `generateStaticParams()`. `app/sitemap.ts`, `app/robots.ts`, and `app/manifest.ts` prerender cleanly at build time.
- **Current config blocker:** [`next.config.ts`](../../the public website Next.js config#L5-L6) sets `cacheComponents: true` and `partialPrefetching: true`. Next.js 16's official documentation explicitly states: *"Cache Components and Partial Prefetching are not yet supported with static exports. Disable `cacheComponents` and `partialPrefetching` when using `output: 'export'`."*
- **Recommended solution:** Remove `cacheComponents: true` and `partialPrefetching: true`, set `output: 'export'` in `next.config.ts`, run `npm run build` to emit static HTML/CSS/JS into `out/`, and deploy `out/` directly to **Cloudflare Pages** (zero recurring hosting cost, global CDN, automatic GitHub PR previews, zero Node server maintenance).

### 6.2 Content Migration Plan

| Action | Files / Routes in the public website | Specific Transformation |
| --- | --- | --- |
| **REMOVE (SaaS Artifacts)** | `app/login/page.tsx`, `app/signup/page.tsx`, `app/onboarding/page.tsx`, `components/ui/pricing-section.tsx`, `CONSOLE_URL` in `lib/config.ts` | Delete dead Cloud Console redirect pages, delete fake key-generating onboarding wizard, delete unused `[TODO: $/mo]` pricing component, and remove `NEXT_PUBLIC_CONSOLE_URL`. |
| **REMOVE / REPLACE** | `app/pricing/page.tsx` | Remove "Pricing" from primary nav (`T-Aegis is 100% free & open source`). Either remove `/pricing` or replace with `/install` / `/deployments` explaining free self-hosted options. |
| **RETAIN** | `styles/tokens.css`, `brand/tokens.json`, `components/ui/{Logo,CodeBlock,Button,ProviderLogos}.tsx`, `components/docs/DocsShell.tsx`, `/brand`, `/design` | Keep the visual design system, dark/light theme toggle, syntax highlighting (`shiki`), and doc shell layout. |
| **REWRITE** | `app/page.tsx`, `app/solutions/page.tsx`, `app/security/page.tsx`, `components/ui/{Nav,Footer}.tsx`, `lib/config.ts`, `.env.example`, `app/{sitemap,robots,manifest}.ts` | Reposition honestly around free, open-source, self-hosted AI/MCP/A2A gateway infrastructure. Primary CTAs: **Get T-Aegis** (`/install` or `/docs/getting-started/quickstart`), **Read the Docs** (`/docs`), **View on GitHub** (`https://github.com/rickmwas/t-aegis`). Remove unimplemented SaaS claims ("encrypted cloud key vault", "per-tenant SaaS workspaces", "SAML Cloud Console"). Unify `NEXT_PUBLIC_SITE_URL`. |
| **EXPAND** | `lib/docs.ts` (or MDX/structured docs files), `app/changelog/page.tsx` | Remove all `[TODO]` placeholders; write verified guides for Quick Start (Binary + SQLite), Docker & Docker Compose, Configuration Reference, LLM Providers, MCP & A2A Routing, CEL RBAC & Traffic Auth (`Strict` API keys, OIDC, JWT), Security & Loopback Admin Hardening, Kubernetes/Helm, Backup/Upgrade, and Troubleshooting. Tie `/changelog` to real GitHub Releases. |
| **ADD (New OSS Pages)** | `/install` (or `/get-started`), `/architecture`, `/community` (or `/contributing`), `/about` | Dedicated download/install matrix, clear system architecture page (Rust data plane + embedded operator UI + optional Go K8s controller), contribution & governance guide, and stewardship/attribution page crediting Erick Mwangi, TerraSept Solutions, and upstream `agentgateway`. |

---

## 7. Phased Execution Roadmap

### Phase 0 — Project Foundation, Git Reconciliation & Licensing Compliance
- **Objective:** Establish valid Apache-2.0 licensing, truthful open-source governance, clean Git branch state, and locked architectural decisions before touching product code.
- **Required Work:**
  1. Reconcile local `main` (`c8c90454`) with `origin/main` (`705cb442`).
  2. Restore canonical unmodified Apache License 2.0 text in `t-aegis/LICENSE` (`P0-1`) and add `t-aegis/NOTICE`.
  3. Add explicit `LICENSE` to the public website.
  4. Update `SECURITY.md`, `CONTRIBUTING.md` (replacing `CONTRIBUTION.md`), `CODE_OF_CONDUCT.md`, and `CODEOWNERS` for T-Aegis; archive or clearly annotate inherited LF `CHARTER.md` (`P0-2`).
  5. Enable GitHub Private Vulnerability Reporting and branch protection on `rickmwas/t-aegis`.
- **Dependencies:** Maintainer sign-off from Erick Mwangi on licensing/governance decisions (`ADR-012`).
- **Deliverables:** Clean `main` history, valid `LICENSE` + `NOTICE`, updated root governance docs, accepted ADRs.
- **Definition of Done:** Zero corrupted license files, zero false Linux Foundation claims, `cargo deny check licenses` passes, both repos have clean synced `main` branches.
- **Risks:** Accidental loss of local or remote commits during Git reconciliation if done carelessly; overlooking an embedded third-party notice.
- **Verification Strategy:** `git diff upstream/main -- LICENSE` confirms exact Apache-2.0 text; `git status` clean; `cargo deny check licenses` exits `0`.
- **Estimated Complexity:** **Low**

### Phase 1 — Core Reliability & Default Security Hardening
- **Objective:** Ensure the gateway, UI, and controller compile cleanly, pass existing test suites, and enforce safe loopback-only admin defaults out of the box.
- **Required Work:**
  1. Fix `default_standalone_config` (`crates/agentgateway/src/types/local.rs:60-75`) and admin/UI binding rules so unauthenticated `/ui/` and `/api/*` never bind to `0.0.0.0` / `::` by default (`P0-3`).
  2. Harden operational port defaults (`STATS_ADDR`, `READINESS_ADDR` in standalone vs container mode) and `0600` file permissions on auto-created config/SQLite files (`P1-2`).
  3. Migrate `.github/workflows/pull_request.yml` and `nightly.yml` off `blacksmith-*` runners onto standard GitHub-hosted `ubuntu-24.04` / `macos-15` / `windows-2025` runners (`P0-5`).
  4. Run and stabilize Rust tests (SQLite + Postgres), Go controller tests, and UI Biome lint + Playwright E2E tests (`P1-6`).
  5. Align operator UI header/login branding (`P2-1`) and document config directory behavior (`P1-1`).
- **Dependencies:** Phase 0.
- **Deliverables:** Hardened standalone defaults, working PR CI pipeline on free GitHub Actions runners, green test baseline.
- **Definition of Done:** All PR CI jobs schedule and pass on GitHub free runners; launching `t-aegis` with zero flags binds admin/UI exclusively to loopback (`127.0.0.1` / `::1`) and persists edits to local SQLite `data.db`.
- **Risks:** Free `ubuntu-24.04` (4 vCPU) runners are slower than 8-vCPU Blacksmith runners and have ~14 GB free disk space, which may require Rust debug-info stripping (`CARGO_PROFILE_TEST_DEBUG=0`, already present) or job splitting.
- **Verification Strategy:** Automated PR workflow run on GitHub; `ss -tlnp` / `netstat` verification on fresh standalone startup; integration test asserting `0.0.0.0` is not bound by unauthenticated admin/UI.
- **Estimated Complexity:** **Medium**

### Phase 2 — Distribution & Release Engineering
- **Objective:** Produce working, reproducible native binaries, OCI container images, Docker Compose files, and Helm charts through an automated release pipeline.
- **Required Work:**
  1. Fix binary name (`t-aegis`) across `Dockerfile`, `Dockerfile.s390x`, `Dockerfile.windows`, `Tiltfile`, and `.github/workflows/release.yml` (`P0-4`), adding an `/app/agentgateway` symlink if needed for compatibility.
  2. Migrate `release.yml` off `blacksmith-*` runners (`ubuntu-24.04` + `ubuntu-24.04-arm`) and align GHCR image/chart paths (`ghcr.io/rickmwas/...`) across `Makefile`, `controller/Makefile`, `settings.go`, and Helm `values.yaml` (`P1-4`).
  3. Create root `docker-compose.yml` (SQLite default + optional Postgres profile, `127.0.0.1:15000:15000` admin port binding) and `.env.example` (`P1-3`).
  4. Validate cross-platform release builds (Linux `amd64`/`arm64`, macOS `arm64`, Windows `amd64`) + SHA-256 checksum generation.
- **Dependencies:** Phase 1.
- **Deliverables:** Working `Dockerfile`s, `docker-compose.yml`, aligned Helm charts, tested `release.yml` (`workflow_dispatch` dry run).
- **Definition of Done:** `docker build .` succeeds with embedded UI; `docker compose up` starts cleanly with persistent SQLite volume; Helm template/lint tests pass with real GHCR image coordinates; `release.yml` dry-run builds binaries and multi-arch images cleanly.
- **Risks:** Cross-compilation or ARM64 Rust link times on GitHub Actions; `cosign` / OpenVEX signing permissions in forked `release.yml` requiring workflow adjustments.
- **Verification Strategy:** End-to-end local `docker build` + `docker compose up` smoke test; `helm lint` & `go test ./controller/test/helm/...`; GitHub Actions `workflow_dispatch` dry-run with `skip_gh_release: true`.
- **Estimated Complexity:** **High**

### Phase 3 — Documentation Engineering
- **Objective:** Replace every placeholder and outdated upstream snippet with verified, copy-paste-ready documentation covering local, Docker, and Kubernetes operations.
- **Required Work:**
  1. Author verified guides: 3-Minute Quick Start (Standalone Binary + SQLite), Docker & Docker Compose Guide, Configuration Reference (`config.yaml` & `hybrid` storage mode), LLM Provider Setup (OpenAI, Anthropic, Gemini, Bedrock, Ollama), MCP & A2A Gateway Guide, Security & Authentication Guide (`Strict` API keys, OIDC, CEL RBAC, loopback admin safety, safe reverse-proxy/tunnel rules), Kubernetes & Helm Guide, Backup/Restore/Upgrade Runbook, and Troubleshooting.
  2. Synchronize `t-aegis/README.md` and `DEVELOPMENT.md` with actual binary names (`t-aegis`), ports, and build commands.
- **Dependencies:** Phase 1 and Phase 2 (so documented commands, flags, ports, and image names are final and tested).
- **Deliverables:** Complete technical documentation corpus ready for both `t-aegis/docs/` and the public website.
- **Definition of Done:** Zero `[TODO]` markers remain; every documented command and YAML snippet has been executed or validated against `t-aegis --validate-only`.
- **Risks:** Documentation drifting from config schema if not validated against generated JSON Schema (`make generate-schema`).
- **Verification Strategy:** Run `t-aegis --validate-only -f <snippet.yaml>` across all doc config examples; manual walkthrough of Quick Start on a clean environment.
- **Estimated Complexity:** **Medium**

### Phase 4 — Public Website (`t-aegis.terraseptsolutions.com`) Repositioning & Static Hosting
- **Objective:** Transform the public website into an honest, fast, zero-cost static open-source product and documentation site hosted on Cloudflare Pages.
- **Required Work:**
  1. Update `next.config.ts` (remove `cacheComponents` & `partialPrefetching`, enable `output: 'export'`).
  2. Delete `/login`, `/signup`, `/onboarding`, `components/ui/pricing-section.tsx`, SaaS `/pricing`, and `CONSOLE_URL` (`P0-7`, `P1-5`).
  3. Rewrite Homepage, Solutions/Capabilities, Security, Nav, and Footer for open-source self-hosting; add `/install`, `/architecture`, `/community`, and `/about` (stewardship & `agentgateway` attribution).
  4. Integrate Phase 3 documentation into the public website and unify canonical `NEXT_PUBLIC_SITE_URL` across `lib/config.ts`, `sitemap.ts`, and `robots.ts`.
  5. Configure Cloudflare Pages static build (`npm run build` → `out/`).
- **Dependencies:** Phase 0 (website license/domain confirmation) and Phase 3 (verified documentation content).
- **Deliverables:** Static-exportable the public website, live Cloudflare Pages preview/production configuration.
- **Definition of Done:** `npm run lint` and `npm run build` emit a pure static `out/` bundle with zero broken links, zero references to `console.aegis.terraseptsolutions.com`, and accurate install instructions.
- **Risks:** Broken internal links after removing `/login`, `/signup`, `/pricing`, and `/onboarding` if every CTA and `sitemap.ts`/`robots.ts` entry is not audited.
- **Verification Strategy:** Automated link/grep audit over generated `out/*.html` confirming zero `console.` URLs and zero `[TODO]` strings; local static file server test (`npx serve out`).
- **Estimated Complexity:** **Medium**

### Phase 5 — First Official Public Release (`v0.1.0`)
- **Objective:** Publish the first verified, reproducible, properly attributed open-source release of T-Aegis.
- **Required Work:**
  1. Cut signed Git tag `v0.1.0` on `rickmwas/t-aegis`.
  2. Publish GitHub Release with cross-platform native binaries, `SHA256SUMS`, SBOM/attestations, and release notes explicitly crediting upstream `agentgateway`.
  3. Publish public multi-arch OCI container images and Helm charts to GitHub Container Registry (`ghcr.io`).
  4. Deploy the updated the public website pointing download/install links at `v0.1.0`.
- **Dependencies:** Phases 0–4 complete.
- **Deliverables:** Public GitHub Release `v0.1.0`, public GHCR packages, live updated documentation website.
- **Definition of Done:** A new user on a clean machine can follow the website Quick Start, download `v0.1.0`, verify its SHA-256 checksum, launch `t-aegis`, configure a model in the local UI, and complete a proxied request without errors.
- **Risks:** GHCR package visibility defaulting to private on first push (must be switched to public in GitHub package settings).
- **Verification Strategy:** Clean-room installation smoke test from published public URLs (both native binary and `docker pull`).
- **Estimated Complexity:** **Low**

### Phase 6 — Long-Term Community Maintenance & Upstream Stewardship
- **Objective:** Sustain T-Aegis reliably with security updates, community PR reviews, and constructive upstream alignment.
- **Required Work:**
  1. Periodic upstream `agentgateway` review and selective merge/rebase of security fixes, protocol updates (MCP/A2A), and model catalog updates (`make refresh-model-catalog`).
  2. Contribute generic bug fixes and improvements upstream to `agentgateway/agentgateway`.
  3. Weekly Dependabot / OSV-Scanner (`osv-scanner.toml`) triage, issue/PR reviews, and patch releases.
- **Dependencies:** Phase 5.
- **Deliverables:** Ongoing patch/minor releases, security advisories, upstream PRs, maintained model cost catalog.
- **Definition of Done:** Continuous operational cadence: CI green on `main`, security advisories triaged promptly, divergence from upstream kept modular and well-documented.
- **Risks:** Large upstream refactors causing merge conflicts if T-Aegis makes sweeping gratuitous renames across internal Rust crate/Go package paths (mitigated by keeping internal package names aligned with upstream!).
- **Verification Strategy:** Scheduled `nightly.yml` CI runs, `cargo deny` & `osv-scanner` checks.
- **Estimated Complexity:** **Medium (Ongoing)**

---

## 8. Free Infrastructure Requirements & Realistic Limits

| Need | Selected Free Platform | Realistic Limits & Operational Rules |
| --- | --- | --- |
| **Source, Issues, Releases, Binary Hosting** | **GitHub** (Public repositories `rickmwas/t-aegis`) | Free for public repos; individual release assets limited to 2 GiB per file (T-Aegis binaries are well under this). |
| **CI/CD Pipelines** | **GitHub Actions** (Standard public-repo hosted runners) | Free for public repos on standard runners (`ubuntu-24.04`, `ubuntu-24.04-arm`, `windows-2025`, `macos-15`), subject to concurrency limits (20 total / 5 macOS jobs) and ~14 GB runner disk space. Third-party `blacksmith-*` runners are **not** free and must be removed. |
| **Container & Helm Registry** | **GitHub Container Registry (GHCR)** | Free storage and anonymous pull bandwidth for **public** packages linked to public repos. Must explicitly set package visibility to Public after initial publish. |
| **Website & Docs Hosting** | **Cloudflare Pages** (Static `out/` upload/Git integration) | Free plan covers static assets (`output: 'export'`), custom domains, SSL, and 500 builds/month. **Cannot** run a stateful Node server or proxy data plane for free—nor does our static architecture need one. |
| **Optional Live Demo** | Developer hardware + optional **Cloudflare Tunnel** | Strictly temporary/ephemeral for live demonstrations only—no SLA, never embedded in user install scripts, and **never** pointed at an unauthenticated `/ui/` or `/api/*` admin listener. |

---

## 9. Known Risks & Open Unknowns

### Key Engineering Risks
1. **Gratuitous Internal Renaming Risk:** Renaming internal Rust crates (`crates/agentgateway`) or Go module paths (`github.com/agentgateway/agentgateway`) would break clean upstream merges from `agentgateway/agentgateway`. **Mitigation:** Rename user-facing binary/image/UI surfaces (`t-aegis`), while preserving internal crate and Go module paths.
2. **GitHub Hosted Runner Disk/Time Pressure:** Compiling the full Rust workspace + tests + embedded Node UI on 4-vCPU `ubuntu-24.04` runners requires careful caching (`.github/actions/rust-build-cache`) and `debug = 0` in CI profiles (already configured in `Cargo.toml:325-329`).

### Explicit Unknowns (`UNKNOWN`)
- **Current Test Suite Pass Status (`UNKNOWN`):** 66 Rust test files, 184 Go test files, and 16 UI test files exist, but no builds or tests were executed during this read-only planning phase.
- **Canonical Public Domain Choice (`UNKNOWN`):** the public website references three conflicting domains (`t-aegis.dev`, `aegis.terraseptsolutions.com`, `t-aegis.terraseptsolutions.com`). Erick Mwangi / TerraSept Solutions must confirm which domain they own and will point to Cloudflare Pages.
- **Canonical GHCR Namespace (`UNKNOWN`):** Whether container images will publish under `ghcr.io/rickmwas/t-aegis` (current GitHub owner) or a dedicated GitHub Organization `ghcr.io/t-aegis/t-aegis` (currently assumed by `Makefile:3-4`).
