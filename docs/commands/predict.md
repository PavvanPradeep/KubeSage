# predict command

The `predict` command calculates the deployment risk of a manifest or manifest set. It aggregates insights from static analysis, dependency resolution, and live cluster state to forecast potential deployment failures.

## Usage

```bash
kubesage predict [flags] <file-paths...>
```

## Description

The command executes a standard manifest `analyze` flow and additionally constructs a dependency graph to locate broken resource edges (e.g., cross-referencing a non-existent ConfigMap).
If a cluster connection is available (using the `KUBECONFIG` environment variable or the `--kubeconfig` CLI flag), it validates the required resources against the live cluster environment (e.g., assessing namespace declarations, node allocatable capacity, and quota limits).

Risk levels are assigned as follows:
* `CRITICAL`: Triggered by any CRITICAL static issue or failed cluster capacity check.
* `HIGH`: Triggered by any HIGH static issue, dependency selector mismatch, or multiple MEDIUM issues.
* `MEDIUM`: Triggered by a single MEDIUM static issue.
* `LOW`: Result of having only minor or no issues.

## Flags

* `--kubeconfig`: Define the path to the local kubeconfig file for providing live cluster context analysis.
* `--output-format`, `-o`: Determine the output formatting. Acceptable values: `text`, `json`, `yaml`. Default: `text`.

## Exit Codes

* Return `0`: If the calculated overall risk is LOW or MEDIUM.
* Return `1`: If the calculated overall risk is HIGH or CRITICAL.
