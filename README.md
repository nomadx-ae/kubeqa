<p align="center">
  <img src="https://kubernetes.qa/images/kubeqa-logo.svg" alt="kubeqa logo" width="200"/>
</p>

<h1 align="center">kubeqa</h1>

<p align="center">
  <strong>Open-source Kubernetes QA platform</strong><br>
  Health scanning, chaos testing, compliance auditing, and deployment gates -- in a single CLI.
</p>

<p align="center">
  <a href="https://github.com/nomadx-ae/kubeqa/releases"><img src="https://img.shields.io/github/v/release/nomadx-ae/kubeqa?style=flat-square" alt="Release"></a>
  <a href="https://github.com/nomadx-ae/kubeqa/actions"><img src="https://img.shields.io/github/actions/workflow/status/nomadx-ae/kubeqa/ci.yaml?style=flat-square" alt="CI"></a>
  <a href="https://goreportcard.com/report/github.com/nomadx-ae/kubeqa"><img src="https://goreportcard.com/badge/github.com/nomadx-ae/kubeqa?style=flat-square" alt="Go Report Card"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue?style=flat-square" alt="License"></a>
  <a href="https://kubernetes.qa"><img src="https://img.shields.io/badge/docs-kubernetes.qa-818cf8?style=flat-square" alt="Docs"></a>
</p>

---

## Why kubeqa?

Most Kubernetes teams cobble together 5-10 separate tools to answer one question: **"Is this cluster production-ready?"**

kubeqa answers that question with a single command:

```bash
kubeqa health scan
```

You get a 0-100 health score across 8 dimensions, compliance audit results against 11 frameworks, chaos resilience testing, and deployment gates for CI/CD -- all from one binary.

## Quick Start

### Install

```bash
# Homebrew (macOS/Linux)
brew install nomadx-ae/tap/kubeqa

# Go
go install github.com/nomadx-ae/kubeqa@latest

# Docker
docker run --rm -v ~/.kube:/root/.kube ghcr.io/nomadx-ae/kubeqa health scan
```

### First Scan

```bash
# Scan your current cluster
kubeqa health scan

# Target a specific context and namespace
kubeqa health scan -c production -n default

# Output as JSON
kubeqa health scan -o json
```

## Modules

### Health Scanner

Scan your cluster across 8 dimensions and get a 0-100 score:

```bash
kubeqa health scan              # Full scan, all namespaces
kubeqa health scan -n kube-system  # Single namespace
kubeqa health score             # Show last score
```

**Dimensions:** resources, security, networking, storage, availability, observability, configuration, cost

### Chaos Testing

Run controlled resilience experiments:

```bash
kubeqa chaos list                                  # List experiments
kubeqa chaos run pod-failure -n default             # Kill random pods
kubeqa chaos run network-latency -n default --duration 60s  # Inject latency
kubeqa chaos run pod-failure --dry-run              # Preview only
```

**Experiments:** pod-failure, network-latency, network-partition, node-drain, cpu-stress, memory-stress, dns-failure, disk-pressure

### Compliance Auditor

Audit against industry frameworks:

```bash
kubeqa compliance list-frameworks                   # List frameworks
kubeqa compliance audit --framework cis-1.8         # CIS Benchmark
kubeqa compliance audit --framework pci-dss --evidence  # With evidence
kubeqa compliance audit --framework nesa            # UAE NESA
```

**Frameworks:** CIS 1.8, CIS EKS/AKS/GKE, NSA/CISA, PSS, SOC 2, HIPAA, PCI DSS, NESA (UAE), NCA ECC (Saudi)

### Deployment Gates

Block bad deployments in CI/CD:

```bash
kubeqa gate check ./k8s/manifests/                  # Check manifests
kubeqa gate check ./helm/my-chart/ --fail-on high   # Fail on high severity
kubeqa gate check -f deployment.yaml --policy prod.yaml  # Custom policy
```

### Reports

Generate combined reports:

```bash
kubeqa report full                  # HTML report
kubeqa report full --format json    # JSON export
kubeqa report full --open           # Open in browser
```

## Architecture

```
kubeqa
  |-- cmd/           # Cobra CLI commands
  |-- pkg/
  |   |-- k8s/       # Kubernetes client wrapper
  |   |-- health/    # Health scanner (8 dimensions)
  |   |-- chaos/     # Chaos experiment runner
  |   |-- compliance/# Compliance auditor (11 frameworks)
  |   |-- gate/      # Deployment gate checker
  |-- main.go        # Entry point
```

## Comparison

| Feature | kubeqa | kube-bench | Polaris | Popeye | Litmus |
|---------|--------|------------|---------|--------|--------|
| Health scoring | 8 dimensions | - | partial | partial | - |
| Chaos testing | built-in | - | - | - | separate CRDs |
| Compliance | 11 frameworks | CIS only | - | - | - |
| Deployment gates | built-in | - | built-in | - | - |
| GCC frameworks | NESA, NCA | - | - | - | - |
| Single binary | yes | yes | yes | yes | no |
| No CRDs needed | yes | yes | yes | yes | no |

## Building from Source

```bash
git clone https://github.com/nomadx-ae/kubeqa.git
cd kubeqa
make build
./bin/kubeqa version
```

## Contributing

We welcome contributions. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Apache License 2.0 -- see [LICENSE](LICENSE) for details.

## Community

- Documentation: [kubernetes.qa](https://kubernetes.qa)
- GitHub Issues: [github.com/nomadx-ae/kubeqa/issues](https://github.com/nomadx-ae/kubeqa/issues)
- Discussions: [github.com/nomadx-ae/kubeqa/discussions](https://github.com/nomadx-ae/kubeqa/discussions)

---

<p align="center">
  Built by <a href="https://nomadx.ae">NomadX</a> -- AI Agents & Kubernetes Consultancy, Dubai
</p>
