# Acme Accounts Service

Acme Accounts Service is the internal backend service responsible for customer account records, balances, and account-level operations used by the Acme banking platform.

## Overview

This service acts as the source of truth for customer accounts. It exposes APIs consumed by the mobile and web banking applications and integrates with adjacent services for authentication, ledger updates, and customer support workflows.

## Responsibilities

- Maintain customer account profiles and status
- Return current and available balances
- Support account linking and lifecycle operations
- Coordinate with transaction and authentication services
- Provide audit-friendly account events for downstream systems

## Suggested Stack

- Go service runtime
- RESTful APIs
- In-memory repository for the simulation scaffold
- Relational database for account data in a future phase
- Containerized deployment in staging and production

## Current Implementation

This repository now contains a minimal Go microservice that exposes health and account listing endpoints. It is intentionally lightweight so the project reads like a real service while staying easy to extend.

## Repository Layout

- `.github/workflows/` - CI and repository automation
- `src/` - service implementation
- `config/` - runtime and service configuration
- `tests/` - automated tests
- `docs/` - API notes and operational runbooks

## Local Development

A typical workflow for this service would include:

1. Boot the local dependencies required by the service.
2. Run the service with a development configuration profile.
3. Execute unit and integration tests before merge.
4. Verify API compatibility with the frontend clients.

## Operational Notes

The service should be treated as sensitive infrastructure. Configuration values, database credentials, and message broker secrets must be injected through the deployment environment rather than committed to the repository.

## Automation

This repository includes a DevXP analysis workflow that runs on pushes to `main` and publishes repository metrics for internal reporting.

## Contributors
@max-delegate
@henry-ferrari