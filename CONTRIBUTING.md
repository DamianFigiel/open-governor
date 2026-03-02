# Contributing to Open Governor

Thank you for considering a contribution to Open Governor. This document explains how to set up the project, the standards we follow, and the process for getting your changes merged.

---

## Development Environment

### Prerequisites

- Go 1.21+
- Python 3.10+
- Node.js 20+
- Docker and Docker Compose
- OPA CLI (for policy tests)

### Setup

1. Fork and clone the repository:

```bash
git clone https://github.com/<your-fork>/open-governor.git
cd open-governor
```

2. Copy the example environment file:

```bash
cp .env.example .env
```

3. Start the infrastructure containers:

```bash
make dev
```

4. Apply database migrations:

```bash
make migrate-up
make migrate-clickhouse
```

5. Install dashboard dependencies:

```bash
cd dashboard && npm install
```

6. Install FinOps dependencies:

```bash
cd finops
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

You are now ready to run any service with `make run-<service>`.

---

## Code Style

### Go

All Go code must pass `gofmt` and `golangci-lint`. Run:

```bash
gofmt -w .
golangci-lint run ./...
```

### Python

Python code in the `finops/` directory is formatted with `black` and linted with `ruff`:

```bash
black finops/
ruff check finops/
```

### TypeScript

The dashboard uses ESLint. Run from the `dashboard/` directory:

```bash
npm run lint
```

A single `make lint` from the project root runs all three linters.

---

## Running Tests

Run the full test suite:

```bash
make test
```

Or run individual suites:

```bash
make test-go          # Go unit and integration tests
make test-finops      # Python FinOps tests
make test-dashboard   # Next.js dashboard tests
make test-policies    # OPA Rego policy tests
```

All tests must pass before a pull request will be reviewed.

---

## Pull Request Process

1. **Create a branch** from `main`:

```bash
git checkout -b feature/my-change
```

2. **Make your changes.** Keep commits focused on a single concern.

3. **Run the full test suite** (`make test`) and the linters (`make lint`).

4. **Push your branch** and open a pull request against `main`.

5. **Fill in the PR template.** Describe the change, link related issues, and note any breaking changes.

6. **Wait for review.** At least one maintainer approval is required before merging.

### PR Guidelines

- Keep pull requests small and focused. One feature or fix per PR.
- Include tests for new functionality.
- Update documentation if the public API or configuration changes.
- Do not introduce new dependencies without discussing in an issue first.
- Ensure CI passes before requesting review.

---

## Issue Templates

### Bug Report

When filing a bug, please include:

- **Description** -- What happened and what you expected.
- **Steps to reproduce** -- Minimal sequence of actions to trigger the bug.
- **Environment** -- OS, Go/Python/Node versions, Docker version, and relevant config.
- **Logs** -- Any error output or stack traces.

### Feature Request

When proposing a feature, please include:

- **Problem statement** -- What problem does this solve?
- **Proposed solution** -- How should it work?
- **Alternatives considered** -- What else did you think about?
- **Additional context** -- Mockups, links, or related issues.

---

## Code of Conduct

Be respectful and constructive. We are building something together and every contributor deserves a welcoming environment.

---

## License

By contributing to Open Governor, you agree that your contributions will be licensed under the [Apache License 2.0](LICENSE).
