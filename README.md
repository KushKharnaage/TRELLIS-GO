# 🔺 go-trellis

> **Interface Topology & Allocation Sentinel for Go**

[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/go-trellis)](https://goreportcard.com/report/github.com/yourusername/go-trellis)
[![Go Reference](https://pkg.go.dev/badge/github.com/yourusername/go-trellis.svg)](https://pkg.go.dev/github.com/yourusername/go-trellis)

**go-trellis** is a fast, module-aware static analysis tool that understands how Go interfaces, implementations, and consumers fit together. It identifies unnecessary abstractions, disjoint interface responsibilities, test-only method usage, and unused interfaces across an entire Go module.

Unlike syntax-only linters, trellis performs **semantic topology analysis** with `go/packages`, `go/ast`, and `go/types`, including pointer/value receiver implementations, test packages, aliases, embedded interfaces, and `go.work` workspaces.

---

## 🚀 Quick Start

### 📦 Installation

```bash
go install github.com/yourusername/go-trellis/cmd/trellis@latest
```

Verify the installation:

```bash
trellis --help
```

### ⚡ 30-Second Example

Run trellis from the root of a Go module:

```bash
trellis ./...
```

Filter the report while developing:

```bash
trellis --confidence=high --type=split,unused ./...
```

Write a machine-readable report:

```bash
trellis --json --output=trellis-report.json ./...
```

> **Exit codes:** `0` means no suggestions matched, `1` means suggestions were found, and `2` means the analysis could not run or arguments were invalid.

---

## 💡 Example Output

### 🧑‍💻 Human-Readable

```text
example.com/payments.DataProcessor
  /workspace/payments/processor.go:12
  ◈ [MED]  Interface "DataProcessor" has disjoint method usage clusters:
      Cluster 1: {Validate, Save} used by CreateInvoice
      Cluster 2: {Process, Log} used by StreamEvents
  ○ [HIGH] Method "Archive" of interface "DataProcessor" has no production usages.
  ◌ [MED] Method "Validate" is only used in test files.

example.com/payments.UnusedInterface
  /workspace/payments/unused.go:18
  ✗ [HIGH] Interface "UnusedInterface" has 3 methods but is never used anywhere in the module.

Found 4 suggestion(s) across 2 interface(s).
```

**Icons:**

- `◈` — **Split suggestion**
- `○` — **Orphan method**
- `◌` — **Test seam**
- `✗` — **Unused interface**

**Confidence badges:**

- `[HIGH]` — strong evidence
- `[MED]` — moderate evidence
- `[LOW]` — weak or conservative evidence

### 🔧 JSON

```json
{
  "module": "example.com/payments",
  "total_count": 2,
  "suggestions": [
    {
      "Type": "split",
      "Confidence": "medium",
      "InterfacePath": "example.com/payments.DataProcessor",
      "Location": "processor.go:12",
      "Message": "Interface \"DataProcessor\" has disjoint method usage clusters",
      "Details": [
        "Cluster 1: {Validate, Save}",
        "Cluster 2: {Process, Log}"
      ]
    },
    {
      "Type": "unused",
      "Confidence": "high",
      "InterfacePath": "example.com/payments.UnusedInterface",
      "Location": "unused.go:18",
      "Message": "Interface \"UnusedInterface\" has 3 methods but is never used anywhere in the module.",
      "Details": [
        "Methods: [MethodA MethodB MethodC]"
      ]
    }
  ]
}
```

---

## ⚙️ CLI Reference

The package pattern is optional and defaults to `./...`.

| Flag | Description | Example |
|---|---|---|
| `--type` | Comma-separated suggestion filter: `orphan`, `split`, `test-seam`, or `unused` | `trellis --type=split,unused ./...` |
| `--confidence` | Comma-separated confidence filter: `high`, `medium`, or `low` | `trellis --confidence=high ./pkg/...` |
| `--output-format` | Report format: `human`, `json`, or `sarif` | `trellis --output-format=sarif ./...` |
| `--json` | Shorthand for `--output-format=json` | `trellis --json --output=report.json ./...` |
| `--output` | Write the report to a file instead of stdout | `trellis --output=trellis.txt ./...` |
| `--quiet` | Suppress progress and report output; use only the exit code | `trellis --quiet ./...` |

```bash
# Analyze one package
trellis ./internal/service/...

# Report only split and unused findings
trellis --type=split,unused ./...

# Keep only high-confidence findings
trellis --confidence=high ./...

# Emit machine-readable SARIF
trellis --output-format=sarif --output=trellis.sarif ./...
```

**CLI flags override `.trellis.yaml`:** explicitly provided flags take precedence over configuration file values. For example, `--output-format=json` overrides `output.format`, and `--output=report.json` overrides `output.file`.

---

## 🛠️ Configuration

Trellis automatically reads `.trellis.yaml` from the current directory. If the file is absent, it uses the built-in defaults.

### 📄 Full `.trellis.yaml`

```yaml
version: 1

exclude:
  packages:
    - "example.com/acme/internal/generated"
  interfaces:
    - "example.com/acme/processor.DataProcessor"

rules:
  orphan:
    enabled: true
  split:
    enabled: true
    min_methods: 3
  test-seam:
    enabled: true
  unused:
    enabled: true
  allocation:
    enabled: true
    min_confidence: "medium"

output:
  format: "human"
  file: ""
```

### 🧾 Configuration Options

| Option | Description | Default |
|---|---|---|
| `version` | Configuration schema version | `1` |
| `exclude.packages` | Package prefixes excluded from analysis | `[]` |
| `exclude.interfaces` | Fully qualified interface names excluded from analysis | `[]` |
| `rules.orphan.enabled` | Enable orphan-method suggestions | `true` |
| `rules.split.enabled` | Enable disjoint-cluster split suggestions | `true` |
| `rules.split.min_methods` | Minimum interface method count required for split analysis | `3` |
| `rules.test-seam.enabled` | Enable test-only method suggestions | `true` |
| `rules.unused.enabled` | Enable never-used interface suggestions | `true` |
| `rules.allocation.enabled` | Enable allocation-related analysis | `true` |
| `rules.allocation.min_confidence` | Allocation finding threshold: `high`, `medium`, or `low` | `medium` |
| `output.format` | Output format: `human`, `json`, or `sarif` | `human` |
| `output.file` | Optional report destination; an empty value writes to stdout | `""` |

---

## 🔄 CI/CD Integration

All pipeline examples treat findings as **exit code `1`** and infrastructure/runtime failures as **exit code `2`**.

### 🐙 GitHub Actions

Generate SARIF and upload it to GitHub Code Scanning:

```yaml
name: trellis

on:
  pull_request:
  push:
    branches: [main]

permissions:
  contents: read
  security-events: write

jobs:
  analyze:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: "stable"

      - name: Install trellis
        run: go install github.com/yourusername/go-trellis/cmd/trellis@latest

      - name: Analyze interface topology
        run: trellis --output-format=sarif --output=trellis.sarif ./...
        continue-on-error: true

      - name: Upload SARIF to Code Scanning
        uses: github/codeql-action/upload-sarif@v3
        if: always()
        with:
          sarif_file: trellis.sarif
```

### 🦊 GitLab CI

Generate a Code Quality artifact:

```yaml
trellis:
  stage: test
  image: golang:latest
  before_script:
    - go install github.com/yourusername/go-trellis/cmd/trellis@latest
  script:
    - trellis --json --output=trellis.json ./... || test $? -eq 1
    - |
      jq '[.suggestions[] | {
        description: (.Message),
        check_name: ("trellis-" + .Type),
        fingerprint: (.InterfacePath + ":" + (.Location)),
        severity: (if .Confidence == "high" then "major"
                   elif .Confidence == "medium" then "minor"
                   else "info" end),
        location: {
          path: ((.Location | split(":")[0]) // "unknown"),
          lines: {begin: ((.Location | split(":")[1] // "1") | tonumber)}
        }
      }]' trellis.json > gl-code-quality-report.json
  artifacts:
    when: always
    reports:
      codequality: gl-code-quality-report.json
```

> Install `jq` in a minimal image, or use an image that already provides it.

### 🐚 Generic Bash CI

```bash
#!/usr/bin/env bash
set -u

trellis --output-format=json --output=trellis-report.json ./...
status=$?

case "$status" in
  0)
    echo "trellis: no findings"
    ;;
  1)
    echo "trellis: findings detected"
    # Continue the pipeline or fail explicitly:
    exit 1
    ;;
  2)
    echo "trellis: analysis or configuration error"
    exit 2
    ;;
esac
```

To keep the pipeline running while still publishing the report:

```bash
trellis --output-format=json --output=trellis-report.json ./... || \
  test $? -eq 1
```

---

## 📊 Output Formats

| Format | Purpose |
|---|---|
| **Human** | Terminal-friendly, color-aware report with icons and confidence badges |
| **JSON** | Structured report for CI scripts, dashboards, and custom tooling |
| **SARIF v2.1.0** | Standards-based static-analysis results for GitHub Code Scanning and SARIF-compatible tools |

Select a format with `--output-format=human|json|sarif`, or configure `output.format` in `.trellis.yaml`.

---

## 🧠 Understanding the Suggestions

### ◈ Split Suggestions

Trellis finds callers that use mutually exclusive method subsets and recommends smaller interfaces.

```go
// Before: one broad interface
type Repository interface {
	Create(*Item) error
	Update(*Item) error
	Delete(string) error
	Get(string) (*Item, error)
	List() ([]Item, error)
}

// After: split responsibilities into role-specific interfaces
type ItemWriter interface {
	Create(*Item) error
	Update(*Item) error
	Delete(string) error
}

type ItemReader interface {
	Get(string) (*Item, error)
	List() ([]Item, error)
}
```

By default, split analysis requires at least **3 methods**. Configure the threshold with `rules.split.min_methods`.

### ◌ Test Seams

A test seam means a method is invoked only from test code. It may be intentional dependency-injection support or evidence that the method can be removed or narrowed.

```go
type Clock interface {
	Now() time.Time
}

// Production code uses Clock.Now.
func NewSession(clock Clock) Session {
	return Session{createdAt: clock.Now()}
}

// Tests may also use extra methods that are not production dependencies.
func (FakeClock) Freeze() {}
```

Trellis separates test and production call sites, so test-only usage does not automatically count as production usage.

### ✗ Unused Interfaces

An unused interface has no detected method calls anywhere in the analyzed module.

```go
// No consumers call this interface.
type LegacyExporter interface {
	ExportJSON([]byte) error
	ExportCSV([]byte) error
}
```

Before removing it, verify external consumers, plugin APIs, reflection, or package boundaries that trellis cannot infer.

### ○ Orphan Methods

An orphan method belongs to an interface but has no detected production calls. A test-only method is reported as a **Test Seam** instead; completely unused methods are reported as **Orphans**.

---

## 🏗️ Architecture

```text
┌─────────────────────────────────────────────────────────────┐
│                         trellis CLI                          │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│  loader (go/packages)                                        │
│  • Load entire module graph                                  │
│  • Filter stdlib and dependencies                            │
│  • Workspace-aware (go.work support)                         │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│  topology (go/ast + go/types)                                │
│  • Discover interfaces across all packages                   │
│  • Find implementations (handles pointer/value receivers)    │
│  • Track method usages (handles shadowing, aliases)          │
│  • Separate test vs production usage                         │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│  suggestions                                                 │
│  • Detect orphans, disjoint clusters, test seams             │
│  • Apply config exclusions and rule settings                 │
│  • Protect public APIs                                       │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│  output                                                      │
│  • Human-readable (with colors)                              │
│  • JSON (for CI/CD)                                          │
│  • SARIF v2.1.0 (for GitHub Code Scanning)                   │
└─────────────────────────────────────────────────────────────┘
```

---

## ⚠️ Known Limitations

Trellis intentionally uses a fast AST/type-analysis model rather than full control-flow or SSA analysis. The following cases may not be inferred:

1. **Generics** — generic interface constraints and instantiated type arguments have limited inference.
2. **Reflection** — interfaces invoked through `reflect`, callbacks, registries, or dynamic dispatch are not visible as direct method calls.
3. **Struct fields** — interface method calls reached only through nested struct fields or indirect field access may be missed.
4. **Cross-module** — external modules and implementations outside the loaded module graph cannot be fully analyzed.
5. **Indexed access** — calls reached through slices, maps, or computed/indexed expressions may not be resolved.

These are **by design for performance**: trellis favors deterministic, fast module-wide analysis over expensive whole-program data-flow analysis. A future SSA-based analysis pass is planned to improve precision for generics, dynamic dispatch, indirect access, and cross-package call flows.

---

## 🤝 Contributing & Development Setup

Contributions are welcome.

1. Fork the repository.
2. Create a focused feature or fix branch.
3. Make and test your changes.
4. Open a pull request with motivation, behavior changes, and validation details.

```bash
# Install module dependencies
go mod download

# Run the complete test suite
go test ./...

# Build trellis
go build ./cmd/trellis
```

For the fastest feedback loop, run only the relevant package tests first, then run the complete suite:

```bash
go test ./internal/suggestions
go test ./...
```

Please keep changes focused, preserve deterministic output, and add tests for new analysis behavior.

---

## 📜 License & Acknowledgments

go-trellis is released under the **MIT License**.

Special thanks to:

- [`golang.org/x/tools/go/packages`](https://pkg.go.dev/golang.org/x/tools/go/packages) — package loading and module graph discovery
- [`golang.org/x/tools/go/analysis`](https://pkg.go.dev/golang.org/x/tools/go/analysis) — Go static-analysis conventions and infrastructure
- [`gopkg.in/yaml.v3`](https://pkg.go.dev/gopkg.in/yaml.v3) — YAML configuration parsing

---

## 🗺️ Roadmap

- Allocation analysis
- Editor integrations
- Config hot-reload
- Interactive mode
- Graph-based splitting

Made with ❤️ for the Go community
