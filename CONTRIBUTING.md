# Contributing to T-Aegis

Thank you for contributing to **T-Aegis**! Please read our [Code of Conduct](CODE_OF_CONDUCT.md) and [Open-Source Project Charter](docs/OPEN_SOURCE_PROJECT_CHARTER.md).

## Getting Started

1. **Fork the repository** on GitHub (`https://github.com/rickmwas/t-aegis`).
2. **Clone your fork:**
   ```bash
   git clone https://github.com/YOUR-USERNAME/t-aegis.git
   cd t-aegis
   ```
3. **Create a feature branch:**
   ```bash
   git checkout -b feat/your-feature-name
   ```

## Coding & Verification Standards

- **Rust Data Plane:**
  - Format & lint: `make lint`
  - Run tests: `make test`
- **Built-in Operator UI (`ui/`):**
  - Format & lint: `cd ui && pnpm check:fix && pnpm lint`
  - Build & E2E tests: `cd ui && pnpm build && pnpm test:e2e`
- **Go Kubernetes Controller & CLI (`controller/`):**
  - Run unit tests: `go test -race ./controller/...`

## Commit & Pull Request Conventions

Follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `refactor:`, `perf:`, `test:`, `chore:`). Include tests and documentation updates alongside user-facing changes.

## License

By submitting a contribution to T-Aegis, you agree that your contribution is licensed under the [Apache License, Version 2.0](LICENSE).
