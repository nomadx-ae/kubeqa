# Contributing to kubeqa

Thank you for your interest in contributing to kubeqa. This guide covers everything you need to get started.

## Prerequisites

- **Go 1.22+** -- [install instructions](https://go.dev/doc/install)
- **kubectl** configured with access to a Kubernetes cluster (for integration tests)
- **golangci-lint** -- `go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest`

## Getting Started

```bash
# Clone the repository
git clone https://github.com/nomadx-ae/kubeqa.git
cd kubeqa

# Build
make build

# Run tests
make test

# Run linter
make lint

# Run all checks
make check
```

## Branch Naming

Use the following prefixes for branch names:

- `feature/*` -- new features (e.g., `feature/resource-quota-check`)
- `fix/*` -- bug fixes (e.g., `fix/nil-pointer-on-empty-namespace`)
- `docs/*` -- documentation changes
- `refactor/*` -- code refactoring without behavior changes
- `test/*` -- adding or updating tests
- `ci/*` -- CI/CD pipeline changes

## Commit Messages

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <description>

[optional body]
```

**Types:** `feat`, `fix`, `docs`, `test`, `refactor`, `ci`, `chore`

**Scopes:** `health`, `chaos`, `compliance`, `gate`, `k8s`, `cli`, `report`

**Examples:**

```
feat(health): add resource quota dimension checks
fix(compliance): handle nil pod security context in CIS 5.2.1
docs(readme): add GKE quick start example
test(chaos): add pod-failure integration test
```

## Pull Request Process

1. Fork the repository and create your branch from `main`.
2. Write tests for any new functionality.
3. Ensure all checks pass: `make check`
4. Update documentation if you changed user-facing behavior.
5. Open a pull request with a clear title and description.
6. A maintainer will review your PR. Address any feedback.
7. Once approved, a maintainer will merge your PR.

### PR Checklist

- [ ] Tests pass (`make test`)
- [ ] Linter passes (`make lint`)
- [ ] Build succeeds (`make build`)
- [ ] Commit messages follow conventional commits
- [ ] Documentation updated (if applicable)

## Code Style

- Follow standard Go conventions (`gofmt`, `go vet`)
- Use meaningful variable and function names
- Add comments for exported types and functions
- Keep functions focused and small
- Prefer returning errors over panicking

## Reporting Issues

Use [GitHub Issues](https://github.com/nomadx-ae/kubeqa/issues) to report bugs or request features. Include:

- kubeqa version (`kubeqa version`)
- Kubernetes version (`kubectl version`)
- Steps to reproduce
- Expected vs actual behavior

## Code of Conduct

This project follows the [Contributor Covenant Code of Conduct](https://www.contributor-covenant.org/version/2/1/code_of_conduct/). By participating, you agree to uphold this code. Report unacceptable behavior to conduct@nomadx.ae.

## License

By contributing to kubeqa, you agree that your contributions will be licensed under the Apache License 2.0.
