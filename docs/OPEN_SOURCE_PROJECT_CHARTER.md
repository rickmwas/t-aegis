# T-Aegis — Open-Source Project Charter

**Status:** Proposed Foundation Document (Requires Maintainer & Legal Sign-Off on Section 7)  
**Repository:** `https://github.com/rickmwas/t-aegis` (`t-aegis`) and `https://github.com/rickmwas/t-aegis-web` (`t-aegis-web`)  
**Proposed Maintainer:** Erick Mwangi  
**Proposed Organizational Steward:** TerraSept Solutions  
**Upstream Lineage:** Forked from [`agentgateway/agentgateway`](https://github.com/agentgateway/agentgateway) (Apache License 2.0)

> [!IMPORTANT]
> This charter establishes the open-source mission, stewardship model, attribution obligations, and scope of **T-Aegis**. Note that the root [`CHARTER.md`](../CHARTER.md) currently present in this repository is the inherited upstream *Linux Foundation (`LF Projects, LLC`) Technical Charter for `agentgateway`*. T-Aegis is **not** a Series of LF Projects, LLC and does not claim Linux Foundation endorsement or stewardship. Replacing or archiving root governance files is deferred to Phase 0 implementation after human review (see Section 7).

---

## 1. Mission

T-Aegis exists to make **production-grade AI agent connectivity, security, observability, and governance freely accessible** to every developer, student, researcher, startup, and enterprise—running entirely on infrastructure they own and control.

---

## 2. Project Purpose

Modern AI systems increasingly connect Large Language Models (LLMs), external tools via the Model Context Protocol (MCP), and collaborating peer agents via Agent-to-Agent (A2A) protocols. Without a dedicated data-plane control point, teams scatter raw provider API keys across scripts, lack deterministic authorization over tool calls, cannot enforce spend or token budgets, and have little visibility into prompts, completions, and latency.

T-Aegis provides a **free, self-hosted, open-source AI and agent gateway** that solves these infrastructure problems out of the box—without forcing adopters behind a hosted SaaS login, per-seat paywall, or proprietary cloud control plane.

---

## 3. Product Definition

T-Aegis consists of **two public repositories** and **one embedded operational interface**:

### 3.1 T-Aegis Gateway (`t-aegis` repository)
The downloadable, self-hosted software stack, comprising:
- **Rust Data-Plane Gateway (`crates/agentgateway-app`, `crates/agentgateway`):** High-performance proxy supporting OpenAI-compatible multi-provider LLM routing, MCP tool federation (`stdio`, SSE, Streamable HTTP, OpenAPI), A2A agent routing, traffic authentication (OIDC, JWT, SHA-256 API keys, Basic Auth, OAuth, `ext_authz`), CEL policy enforcement, guardrails, token/cost budgets, SQLite/PostgreSQL persistence, and OpenTelemetry metrics/logs/traces.
- **Built-in Gateway Operator UI (`ui/`):** An embedded single-gateway React/Vite administration console served directly by the Rust binary (`/ui/`) for configuring models, providers, MCP targets, routes, policies, virtual API keys, budgets, playgrounds, and request log analytics on **that individual gateway installation**.
- **Go Kubernetes Controller & CLI (`controller/cmd/agentgateway`, `controller/cmd/agctl`):** An optional Kubernetes Gateway API + `agentgateway.dev/v1alpha1` CRD control plane communicating with gateway pods over gRPC xDS v3, paired with an operator CLI.

### 3.2 T-Aegis Public Website & Documentation Portal (`t-aegis-web` repository)
A public, static informational website and documentation portal whose sole responsibilities are:
- Explaining what T-Aegis does and how its architecture works.
- Providing accurate installation, configuration, security, and operational documentation.
- Publishing release notes, changelogs, and contribution guides.
- Linking directly to GitHub releases, container images, issue trackers, and discussions.

It has **no** user accounts, **no** SaaS authentication, **no** billing system, and **no** runtime connection to a user's self-hosted T-Aegis gateway.

---

## 4. Intended Users

1. **Independent Developers & Builders:** Running a single `t-aegis` binary on a laptop or VPS with local SQLite persistence to unify LLM keys, MCP servers, and local observability.
2. **Students, Educators & Researchers:** Experimenting with agentic protocols (MCP, A2A), guardrails, CEL authorization, and token cost tracking at zero software cost.
3. **Engineering Teams & Small/Medium Businesses:** Deploying T-Aegis via Docker or Docker Compose on private servers or VPCs to centralize provider credentials, enforce budgets, and audit agent tool usage.
4. **Platform & Infrastructure Engineers:** Orchestrating T-Aegis proxies declaratively across Kubernetes clusters using Helm, Gateway API resources, and the Go xDS controller.

---

## 5. Foundational Commitments & Self-Hosting Philosophy

All technical and product decisions in T-Aegis are bound by ten principles:

1. **Permanently Free and Open-Source Core:** The T-Aegis gateway, operator UI, CLI, and Kubernetes controller are free and open-source software.
2. **Full User Ownership:** Users download, install, operate, and upgrade their own deployments on hardware or cloud accounts they control.
3. **Data & Credential Sovereignty:** Configuration files, SQLite/PostgreSQL databases, request logs, prompts, and upstream provider credentials remain strictly inside the user's environment. No telemetry or credentials phone home to T-Aegis or TerraSept Solutions.
4. **Local-First & Practical Self-Hosting:** A single native binary with embedded SQLite (`crates/agentgateway/src/database.rs`) is the primary default experience.
5. **Zero Mandatory Cloud Dependencies:** Cloud accounts, external databases, and Kubernetes clusters are optional—never required for normal gateway operation.
6. **Zero Mandatory Accounts or Subscriptions:** Running T-Aegis never requires registering a T-Aegis account, obtaining a license key, signing into a Cloud Console, or configuring billing.
7. **No Artificial "Open-Core" Crippling:** Security features (OIDC, JWT, CEL RBAC, API key hashing, TLS, guardrails, audit logging) will never be withheld behind a proprietary "Enterprise Edition" paywall.
8. **Documentation & Installation Quality as First-Class Engineering:** Untested install commands, placeholder flags, or broken container builds are treated as release blockers.
9. **Security Over Apparent Convenience:** Administrative endpoints and operator UIs must never be exposed unauthenticated to untrusted networks by default just to make demos look effortless.
10. **Upstream Reciprocity:** Generic bug fixes, performance improvements, and protocol enhancements that benefit the wider ecosystem should be contributed back upstream to `agentgateway/agentgateway` whenever practical.

---

## 6. Project Stewardship & Governance Structure

T-Aegis adopts a lightweight, transparent **Maintainer + Organizational Steward** model appropriate for an independent open-source infrastructure project.

### 6.1 Roles

| Role | Holder / Eligibility | Responsibilities & Authority |
| --- | --- | --- |
| **Founder & Project Maintainer** *(Proposed)* | **Erick Mwangi** (`@rickmwas`) | Technical roadmap authority, final architecture and PR merge approval, release signing and publication, security advisory triage, upstream synchronization strategy. |
| **Organizational Steward** *(Proposed)* | **TerraSept Solutions** | Project sponsorship, public domain stewardship (`terraseptsolutions.com` / project domains), documentation hosting support, community communication, and optional commercial consulting/deployment services that never restrict the open-source license. |
| **Maintainers** *(Future)* | Contributors promoted by Maintainer consensus based on sustained, high-quality contributions | Code review, issue triage, subsystem ownership, release validation. |
| **Contributors** | Any individual or organization submitting accepted code, docs, tests, or bug reports | Retain copyright in their own contributions; license inbound contributions under Apache License 2.0. |
| **Community Participants** | Users, testers, issue reporters, discussion participants | Abide by the Project Code of Conduct; report bugs, share feedback, and propose improvements. |

### 6.2 Core Processes

- **Contribution Review Process:**
  1. All changes enter via GitHub Pull Requests against `main` (direct pushes to `main` should be disabled once branch protection is configured).
  2. Every PR must pass automated CI checks (formatting, clippy/golangci-lint/biome, unit and integration tests, license check via `cargo deny`).
  3. Contributors must clearly disclose non-trivial generative AI assistance and take full human accountability for understanding and testing submitted code.
  4. At least one Maintainer review and approval is required prior to merge.
- **Release Approval Process:**
  1. Releases follow Semantic Versioning (`vMAJOR.MINOR.PATCH`).
  2. A release candidate must pass cross-platform compilation, Docker image build/run smoke tests, embedded UI build verification, and license/attribution checks.
  3. The Project Maintainer approves and tags the release, triggering automated GitHub Release artifacts (binaries + SHA-256 checksums + OCI container images on GHCR).
- **Security Vulnerability Reporting Process:**
  1. Reporters must use **GitHub Private Vulnerability Reporting** on `https://github.com/rickmwas/t-aegis/security/advisories/new` (must be enabled in repository settings) rather than public issues.
  2. The Project Maintainer acknowledges receipt, validates whether a promised security boundary is defeated, develops a fix in a private advisory branch, and publishes a coordinated security release and advisory.
  3. If a vulnerability affects inherited upstream `agentgateway` code, the Maintainer must responsibly report it upstream via `https://github.com/agentgateway/agentgateway/security/advisories/new` first or in coordination with upstream maintainers.

---

## 7. Upstream Attribution & Licensing Review

### 7.1 Provenance: Inherited Work vs. T-Aegis Contributions

Repository evidence (`git log upstream/main..HEAD` and `origin/main`) establishes exact provenance:

- **Inherited Upstream Codebase (>99.9% of `t-aegis`):** Everything up to commit `a2b0f71a` (`upstream/main`) is the work of the **`agentgateway` authors and contributors** (`https://github.com/agentgateway/agentgateway`), including:
  - Prior lineage and copyright notices from **Solo.io, Inc.** (`Copyright 2017 Solo.io, Inc.` in `LICENSE` appendix; `kgateway` controller heritage in `controller/`).
  - Files derived from **Istio `ztunnel`** (`// Originally derived from https://github.com/istio/ztunnel (Apache 2.0 licensed)` in `crates/agentgateway-app/src/lib.rs:1` and `crates/agentgateway/src/management/admin.rs:1`).
  - Embedded permissive sub-crates:
    - `crates/pool` — MIT License, `Copyright (c) 2023-2025 Sean McArthur` (`crates/pool/LICENSE`).
    - `crates/cel-fork/cel` — MIT License, authors Clark McCauley & Alex Snaps (`crates/cel-fork/cel/Cargo.toml:9`).
    - `crates/htpasswd-verify-fork` — Apache-2.0 License, author `aQaTL` (`crates/htpasswd-verify-fork/Cargo.toml:6`).
- **Original T-Aegis Changes in `t-aegis` (to date):**
  - `4e8d7957` (`chore: rebrand to t-aegis` — touched 7 files: `LICENSE`, `Makefile`, `README.md`, `controller/cmd/agentgateway/main.go`, `crates/agentgateway-app/Cargo.toml`, `ui/index.html`, `ui/package.json`).
  - `c8c90454` (`docs: refactor README for t-aegis` on local `main`).
  - `6ce46578` / `705cb442` (Dependabot weekly Cargo bump merged on `origin/main`).
- **Original T-Aegis Work in `t-aegis-web`:**
  - `3fe1517`, `494472a`, `583fd8e` — Next.js marketing and documentation website authored in `rickmwas/t-aegis-web`.

### 7.2 Mandatory Attribution Principles

1. **Never Claim Original Authorship of Inherited Code:** All documentation, release notes, website "About" pages, and repository descriptions must explicitly credit [`agentgateway`](https://github.com/agentgateway/agentgateway) and its contributors under the Apache License 2.0.
2. **Preserve All Existing Copyright & License Headers:** Existing Solo.io, Istio, Sean McArthur (`crates/pool/LICENSE`), `cel-rust`, and contributor notices must remain intact.
3. **Document Modifications Clearly:** Under Apache License 2.0 Section 4(b), modified files must carry prominent notices stating that they were changed.

### 7.3 Critical Licensing & Governance Findings Requiring Human / Legal Review

Inspection of the repositories identified **five concrete licensing and governance issues** that must be reviewed and resolved by Erick Mwangi (and legal counsel if needed) in Phase 0 **before any public binary or container distribution**:

1. **Modified `LICENSE` Text in `t-aegis` (P0 Blocker):**
   - Commit `4e8d7957` deleted lines 91–120 of [`LICENSE`](../LICENSE)—specifically **Apache License 2.0 Subsections `4(a)`, `4(b)`, `4(c)`, and `4(d)`** (the redistribution conditions!).
   - Altering the standard text of the Apache License 2.0 creates a non-standard license document and risks non-compliance with upstream Apache 2.0 Section 4(a) ("You must give any other recipients of the Work or Derivative Works a copy of this License").
   - **Required Action (Human Confirmation):** Restore [`LICENSE`](../LICENSE) to the verbatim, unmodified Apache License, Version 2.0 text from `upstream/main` (`a2b0f71a`).
2. **Inherited Linux Foundation (`LF Projects, LLC`) Governance Claims (P0 Blocker):**
   - [`CHARTER.md`](../CHARTER.md) states the project is *"agentgateway a Series of LF Projects, LLC"* and assigns project trademarks to LF Projects.
   - [`SECURITY.md`](../SECURITY.md#L3-L16) directs vulnerability reports to `agentgateway/agentgateway` and claims *"This project is supported under the Linux Foundation CRA stewardship framework"*.
   - [`CODE_OF_CONDUCT.md`](../CODE_OF_CONDUCT.md) and [`CODEOWNERS`](../CODEOWNERS) reference `@agentgateway/maintainers` and LF Projects governance.
   - **Required Action (Human Confirmation):** Update `SECURITY.md`, `CONTRIBUTION.md` / `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, and `CODEOWNERS` for T-Aegis, and either archive or annotate upstream `CHARTER.md` so T-Aegis never misrepresents affiliation with the Linux Foundation or LF Projects, LLC.
3. **Missing `NOTICE` File for Upstream & Sub-Crate Attribution (P0/P1):**
   - Neither `upstream/main` nor `HEAD` currently includes a root `NOTICE` file. Creating a clear `NOTICE` file in `t-aegis` recording upstream `agentgateway`, Solo.io, Istio `ztunnel`, and embedded MIT/Apache-2.0 forks (`crates/pool`, `crates/cel-fork`, `crates/htpasswd-verify-fork`) provides clean, transparent attribution for source and binary distributions.
4. **Unlicensed `t-aegis-web` Repository (P1):**
   - `t-aegis-web` contains **no `LICENSE` file** and sets `"private": true` in `package.json`.
   - **Required Action (Human Decision):** Choose and add an explicit license for `t-aegis-web` (e.g., Apache-2.0 for code and CC-BY-4.0 or Apache-2.0 for documentation, while keeping TerraSept Solutions / T-Aegis brand marks under standard trademark reservation).
5. **Third-Party Dependency License Verification:**
   - Rust dependencies are checked via [`deny.toml`](../deny.toml), which allows permissive licenses (Apache-2.0, MIT, BSD, ISC, Unicode-3.0, Zlib, etc.) plus `CDLA-Permissive-2.0` for `webpki-roots`. Note that `Cargo.toml` patches 5 crates (`schemars`, `http-serde`, `wiremock`, `async-openai`, `yaml-serde-edit`) from `howardjohn` Git repositories and `google-cloud-auth` from `googleapis/google-cloud-rust`; `cargo deny check licenses` should be executed in CI on every PR.
   - Go dependencies (`go.mod`) and Node/UI dependencies (`ui/package.json`) lack automated license-compliance checks in `deny.toml` and should be scanned prior to `v0.1.0`.

### 7.4 Minimal Governance Documents Required for Public Release

| Document | Target Location | Purpose |
| --- | --- | --- |
| `LICENSE` | Root of `t-aegis` (and `t-aegis-web`) | Unmodified canonical Apache License 2.0 text |
| `NOTICE` | Root of `t-aegis` | Attribution to upstream `agentgateway`, Solo.io, Istio, and embedded forks |
| `docs/OPEN_SOURCE_PROJECT_CHARTER.md` | `docs/` (this file) | Project mission, scope, stewardship, and open-source commitments |
| `CONTRIBUTING.md` | Root of `t-aegis` (updating `CONTRIBUTION.md`) | Fork/PR workflow, DCO/license terms, test requirements, AI usage rules |
| `SECURITY.md` | Root of `t-aegis` | Private vulnerability reporting for `rickmwas/t-aegis` + upstream coordination |
| `CODE_OF_CONDUCT.md` | Root of `t-aegis` | Community standards enforced by T-Aegis maintainers (without false LF claims) |
| `CODEOWNERS` | Root of `t-aegis` | Maps ownership to `@rickmwas` (removing nonexistent `@agentgateway/*` teams) |

---

## 8. Scope Boundaries: What T-Aegis Will and Will Not Become

### What T-Aegis Will Be
- A **fast, reliable, single-binary and containerized AI/agent gateway** for LLM, MCP, A2A, and HTTP/TCP traffic.
- A **local-first operator tool** with embedded SQLite persistence and a private, built-in operator Web UI (`ui/`).
- A **Kubernetes-capable gateway** via optional Helm charts, Gateway API resources, and the Go xDS controller.
- A **well-documented, honestly marketed open-source project** with reproducible builds, signed/checksummed releases, and secure defaults.

### What T-Aegis Will Not Become
- **Not a hosted multi-tenant SaaS Cloud Console:** There is no `console.aegis.terraseptsolutions.com` user portal, no hosted tenant database, and no central T-Aegis control plane required to use the software.
- **Not a subscription, billing, or seat-licensing product:** No Stripe/payment walls, no feature-locked enterprise binaries, and no mandatory user registration.
- **Not a disguised marketing funnel:** The public website (`t-aegis-web`) will never collect fake onboarding credentials or link users to dead SaaS sign-up pages.
- **Not an unattributed proprietary fork:** T-Aegis will always credit `agentgateway` and honor every upstream license obligation.

---

## 9. Long-Term Vision

T-Aegis aims to serve as a **trusted, accessible reference distribution and community hub** for self-hosted AI agent governance—particularly lowering the barrier for developers, researchers, and organizations who need enterprise-grade guardrails, budget controls, and MCP/A2A security on a single machine or simple Docker host without Kubernetes or SaaS lock-in. Over time, TerraSept Solutions and Erick Mwangi intend to grow contributor participation, publish practical deployment blueprints and tutorials, maintain clean alignment with upstream `agentgateway`, and contribute bug fixes and documentation improvements back to the open-source ecosystem.
