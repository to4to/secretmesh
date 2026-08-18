# SecretMesh

SecretMesh is a lightweight, cloud-agnostic secret access broker written in Go.

> 🚧 SecretMesh is currently under active development.

## Vision

SecretMesh aims to provide a unified interface for applications to access secrets from different secret-management backends.

Planned providers include:

- GCP Secret Manager
- AWS Secrets Manager
- Azure Key Vault
- HashiCorp Vault

## Current Status

The project currently contains a minimal Go HTTP server that forms the foundation for the SecretMesh API.

### Implemented

- [x] Go module
- [x] Basic HTTP server
- [x] Development live reload with Air

### Planned

- [ ] Secret management API
- [ ] In-memory secret provider
- [ ] Provider abstraction
- [ ] GCP Secret Manager integration
- [ ] AWS Secrets Manager integration
- [ ] Azure Key Vault integration
- [ ] Authentication
- [ ] Authorization
- [ ] Secret caching
- [ ] Secret rotation
- [ ] Audit logging
- [ ] Rate limiting
- [ ] Prometheus metrics
- [ ] Health and readiness endpoints
- [ ] Unit and integration tests
- [ ] Container support
- [ ] Kubernetes deployment

## Development

### Requirements

- Go 1.26+
- Git
- Air

### Run locally

```bash
go run .
