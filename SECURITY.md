# Security Policy

## Reporting a Vulnerability

To report a security vulnerability in **T-Aegis**, [file a private vulnerability report on GitHub](https://github.com/rickmwas/t-aegis/security/advisories/new).

**Please do not report security vulnerabilities through public GitHub issues.**
If you are unsure whether an issue qualifies as a security vulnerability, report it privately first.

## Vulnerability Scope & Principles

Project maintainers evaluate reports based on whether an attacker can defeat an enforced security boundary without already holding privileged access:

- **Administrative interfaces are privileged:** The built-in Operator UI (`/ui/`) and Admin API (`/api/*`) are designed for local loopback access (`127.0.0.1` / `::1`) or authenticated gateways (`oidc`, `basicAuth`, `jwtAuth`, `apiKey`). Exposing unauthenticated management ports directly to untrusted networks is an operator misconfiguration.
- **Traffic policies & CEL rules:** T-Aegis is responsible for accurately enforcing configured authentication, authorization, and rate/budget policies; operators are responsible for the correctness of their custom CEL expressions and external `ext_authz` / `ext_proc` services.
- **Coordinated disclosure:** When a confirmed vulnerability affects inherited upstream logic, T-Aegis maintainers coordinate responsible private disclosure with upstream security maintainers as appropriate.
