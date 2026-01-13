# OpenTelemetry Collector - File Age Receiver

The **File Age Receiver
** is an OpenTelemetry Collector component that monitors the age of files in specified directories and reports this information as metrics. It is useful for alerting on stale or outdated files matching specific patterns.

---

## Overview

This is an OpenTelemetry Collector receiver component that monitors file age in specified directories and emits metrics. It helps detect stale or outdated files.

### Architecture

#### Core Components

**Factory** (`factory.go`)

- Registers the receiver with the OpenTelemetry Collector
- Creates the receiver instance from configuration
- Uses `scraperhelper` for periodic collection

**Configuration** (`config.go`)

- `Target`: directory, glob pattern, age threshold (minutes), optional tags
- `Config`: collection interval, initial delay, targets list
- Validation: prevents duplicates, validates required fields

**Scraper** (`receiver.go`)

- Core logic: periodically scans directories and checks file ages
- For each target:
    - Uses `filepath.Glob()` to find matching files
    - Checks modification time vs. threshold
    - Records metrics (only non-zero if file exceeds threshold)
    - Emits metrics with resource attributes (file name, path)

**Metadata** (`internal/metadata/`)

- Generated code (from `metadata.yaml`) for:
    - Metric definitions (`file.age` as a gauge)
    - Resource attributes (`file.name`, `file.path`)
    - Configuration structures

#### How It Works

```
┌─────────────────┐
│ Collector Start │
└────────┬────────┘
         │
         ▼
┌─────────────────────────┐
│ Factory creates Receiver │
│ with scraperhelper       │
└────────┬─────────────────┘
         │
         ▼
┌─────────────────────────┐
│ Every collection_interval│
│ (e.g., 5s)              │
└────────┬─────────────────┘
         │
         ▼
┌─────────────────────────┐
│ For each Target:        │
│ 1. Glob files matching  │
│    regex_pattern        │
│ 2. Check file age       │
│ 3. Record metric        │
│ 4. Emit with resource   │
└────────┬─────────────────┘
         │
         ▼
┌─────────────────────────┐
│ Metrics sent to pipeline│
│ (processors → exporters)│
└─────────────────────────┘
```

#### Key Features

- **Periodic scanning**: configurable interval (e.g., every 5 seconds)
- **Pattern matching**: glob patterns (e.g., `*.log`, `fak*`)
- **Age thresholding**: only reports non-zero values if file age exceeds `age_minutes`
- **Resource attributes**: file name and path as resource attributes
- **Custom tags**: per-target tags for additional labeling
- **Error handling**: continues on errors, returns partial scrape errors

#### Metric Output

Produces a `file.age` gauge metric (in seconds) with attributes:

- `file.name`: filename
- `file.dir`: directory path
- `file.regex_pattern`: pattern used
- `file.age_minutes`: threshold configured
- Custom tags: any tags defined per target

The metric value is:

- `0` if file age < threshold
- Actual age in seconds if file age ≥ threshold

#### Use Cases

Useful for monitoring scenarios like:

- Detecting stale log files
- Alerting on outdated data files
- Monitoring file freshness in data pipelines
- Ensuring files are being updated regularly

This is a custom OpenTelemetry component that integrates into the collector pipeline to provide file age monitoring as observability metrics.

---

## Features

- Periodically scans configured directories for files matching given regex patterns.
- Reports file age in minutes as OpenTelemetry metrics.
- Supports configurable file age thresholds.
- Allows enabling resource attributes such as file name and file path.
- Integrates seamlessly into OpenTelemetry Collector pipelines.

---

## Configuration

### Receiver Settings

| Option                | Description                                                                                   | Example         |
|-----------------------|-----------------------------------------------------------------------------------------------|-----------------|
| `collection_interval`  | Interval at which the scraper runs (e.g., `5s`, `1m`).                                       | `5s`            |
| `initial_delay`        | Delay before the first scrape occurs.                                                        | `1s`            |
| `metrics.file.age.enabled` | Enable or disable the `file.age` metric.                                                   | `true`          |
| `resource_attributes`  | Enable resource attributes such as `file.name` and `file.path`.                              | See example     |
| `targets`              | List of directories and filename regex patterns to monitor, with age thresholds in minutes.  | See example     |

### Target Definition

Each target consists of:

- `directory`: The directory to scan for files.
- `regex_pattern`: A glob-style pattern to match filenames.
- `age_minutes`: Minimum age threshold (in minutes) to report for files.

---

## Example Configuration

```yaml
receivers:
  fileage:
    collection_interval: 5s
    initial_delay: 1s
    metrics:
      file.age:
        enabled: true
    resource_attributes:
      file.name:
        enabled: true
      file.path:
        enabled: true

    targets:
      - directory: "/tmp/"
        regex_pattern: "fak*"
        age_minutes: 1


      - directory: "/tmp/"
        regex_pattern: "fake.log"
        age_minutes: 1
        tags:
          tag10: "value10"

      - directory: "/tmp/"
        regex_pattern: "fake2.log"
        age_minutes: 1
        tags:
          tag20: "value20"
          tag21: "value21"

processors:
  nop:

exporters:
  nop:

service:
  pipelines:
    metrics:
      receivers: [ fileage ]
      processors: [ nop ]
      exporters: [ nop ]
```

## Usage

The receiver can be used in a [custom collector build](https://opentelemetry.io/docs/collector/custom-collector/).

Example builder manifest file:

```yaml
dist:
  name: otelcol-dev
  description: Basic OTel Collector distribution for Developers
  output_path: ./otelcol-dev
  otelcol_version: 0.139.0

exporters:
  - gomod: go.opentelemetry.io/collector/exporter/debugexporter v0.139.0

processors:
  - gomod: go.opentelemetry.io/collector/processor/batchprocessor v0.139.0

receivers:
  - gomod: github.com/supersun/otel-fileage-receiver v0.139.0
```

---

## Upgrading Between Versions

When upgrading dependencies in this repository, validate the changes locally:

### 1. Run Tests

```bash
# Run all tests to ensure compatibility
go test ./... -v

# Run specific test suites
go test ./... -run TestFileAgeScraper_Integration
go test ./... -run TestConfigValidation
```

### 2. Verify Build

```bash
# Ensure the code compiles without errors
go build ./...

# If using vendor directory, sync it
go mod vendor
```

### 3. Check for Breaking Changes

```bash
# Review any compilation errors or warnings
go build ./... 2>&1 | grep -i error

# Check for deprecated API usage
go vet ./...
```

### 4. Create and Push Release Tag

After validation passes, create a new tag for the release so users can reference it in their build manifests. Tags follow the format
`v0.x.x` (e.g., `v0.128.0`, `v0.139.0`):

```bash
# Set the TAG environment variable and push (replace v0.139.0 with the appropriate version)
TAG=v0.139.0 make push-tags
```

This will create an annotated tag with the message "Version v0.139.0" and push it to the remote repository.

Users can then reference this tag in their builder manifest:

```yaml
receivers:
  - gomod: gitlab.lblw.ca/sre/monitoring-tools/opentelemetry/custom-otel-components/receivers/fileagereceiver v0.139.0
```

### Common Breaking Changes to Watch For

When upgrading OpenTelemetry Collector versions, watch for:

1. **Deprecated API removal**: Check for removed interfaces or methods
2. **Configuration format changes**: Telemetry configuration formats may change (e.g.,
   `service.telemetry.logs` was deprecated)
3. **Import path changes**: Package locations may be reorganized
4. **Interface changes**: Scraper interfaces may evolve

### Update Checklist

- [ ] Update dependencies using one of these methods:
    - Option 1: Use make target: `make update-deps` (runs `go get -u -v ./...` and `go mod tidy`)
    - Option 2: Update all dependencies to latest: `go get -u -v ./...` then `go mod tidy`
    - Option 3: Manually update
      `go.mod` with specific versions (v1.45.0 for v1.x packages, v0.139.0 for v0.x packages) then `go mod tidy`
- [ ] Remove any deprecated code or configuration
- [ ] Run tests: `go test ./... -v`
- [ ] Verify build: `go build ./...`
- [ ] Check for linter errors
- [ ] Update README version references
- [ ] Create and push release tag: `TAG=v0.139.0 make push-tags`

### Version Compatibility

| Receiver Version | OpenTelemetry Collector Version | Notes |
|----------------|----------------------------------|-------|
| v0.139.0 | v0.139.0 | Latest version with updated dependencies |
| v0.128.x | v0.128.0 | Previous stable version |

**Note
**: Always check the [OpenTelemetry Collector release notes](https://github.com/open-telemetry/opentelemetry-collector/releases) for breaking changes when upgrading between major or minor versions.

---

## Sample metrics output

When configured, the receiver will produce metrics like the following:

```plaintext
file_age_seconds{file_age_minutes="1",file_dir="/tmp/",file_name="fake.log",file_regex_pattern="fak*",label1="value1",otel_scope_version="0.139.0"} 71.979725453
file_age_seconds{file_age_minutes="1",file_dir="/tmp/",file_name="fake2.log",file_regex_pattern="fak*",label1="value1",otel_scope_version="0.139.0"} 0
file_age_seconds{file_age_minutes="1",file_dir="/tmp/",file_name="fake.log",file_regex_pattern="fake.log",label1="value1",otel_scope_version="0.139.0",tag10="value10"} 71.979972453
file_age_seconds{file_age_minutes="1",file_dir="/tmp/",file_name="fake2.log",file_regex_pattern="fake2.log",label1="value1",otel_scope_version="0.139.0",tag20="value20",tag21="value21"} 0    
```
