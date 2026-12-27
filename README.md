# warden

A lightweight synthetic endpoint monitor written in **Go**, deployed on **AWS** with **Terraform**, **Docker Compose**, **GitHub Actions**, and **Prometheus/Grafana**.

warden periodically probes configured HTTP endpoints, records status and latency metrics, exposes health and Prometheus endpoints, and supports alerting against defined SLOs.

## Architecture & Stack
- **Application:** Go (`log/slog` structured JSON logs, graceful shutdown, `/healthz`, `/readyz`, `/metrics`, REST API)
- **Containers:** Docker (multi-stage, non-root, read-only root filesystem) & Docker Compose
- **Infrastructure:** Modular Terraform with remote S3 state (versioned, encrypted) and DynamoDB locking
- **AWS Services:** EC2 (`t2.micro` / `t3.micro`), VPC, ECR, S3, DynamoDB, SSM Parameter Store & Session Manager, CloudWatch
- **CI/CD:** GitHub Actions with AWS OIDC, immutable git-SHA image tags, security scanning, smoke tests, and rollback
- **Observability:** Prometheus, Grafana, Alertmanager, SLOs & error budgets, k6 load testing

## Security & Operational Practices
- **No static secrets or open SSH:** Instance access uses AWS SSM Session Manager (port 22 closed); runtime configuration lives in SSM Parameter Store; CI/CD authenticates via GitHub Actions OIDC.
- **Automated security checks:** Least-privilege IAM, `govulncheck`, Trivy container scanning, and `tflint` / `checkov` checks on Terraform.
- **Observability:** Structured JSON logging with correlation IDs, RED metrics (Rate, Errors, Duration), synthetic probe histograms, and SLO-based alerting rules.
- **Documentation:** Architecture Decision Records (`docs/adr/`), operational runbooks (`docs/runbooks/`), load-test baselines, and incident postmortems (`docs/postmortems/`).

## Implementation Plan
- [ ] **Phase 1: AWS Guardrails & Repo Setup** — MFA, IAM user, billing budget alert, single-region convention, repo skeleton
- [ ] **Phase 2: Go Service** — `cmd/server` & `internal/*` layout, `log/slog`, graceful shutdown, `/healthz`, `/readyz`, `/metrics`, unit tests with `-race`
- [ ] **Phase 3: Containerization** — multi-stage minimal Dockerfile, non-root user, read-only root FS, `.dockerignore`, Trivy scan
- [ ] **Phase 4: Terraform Infrastructure** — remote state bootstrap (S3 + DynamoDB), `network`/`iam`/`ecr`/`compute` modules, cost-allocation tags, SSM access
- [ ] **Phase 5: CI/CD Pipeline** — GitHub Actions with OIDC, PR checks (`govulncheck`, tests, `terraform plan`), ECR push with git-SHA tags, deploy + smoke test + rollback
- [ ] **Phase 6: Observability & Reliability** — Prometheus + Grafana + Alertmanager, SLIs/SLOs & error budget, k6 load test baseline, ADRs, runbooks, failure drill & postmortem
