# analyze command

The `analyze` command performs static analysis on Kubernetes manifests to identify configuration issues prior to deployment.

## Usage

```bash
kubesage analyze [flags] <file-paths...>
```

## Description

The command parses one or multiple YAML files and evaluates them against internal rules. It checks for:
* Image placeholders (e.g., `:latest` tag).
* Missing resource limitations (`requests` and `limits`).
* Missing readiness and liveness probes.
* Unsafe security contexts (`privileged: true`, `runAsNonRoot: false`).
* Usage of deprecated Kubernetes API versions.

If the internal Dependency Graph is evaluated (during the command execution workflow), it validates references between parsed resources (e.g., verifying a Service selector matches deployed Pods, or an Ingress references a declared Service).

## Flags

* `--output-format`, `-o`: Determine the output formatting. Acceptable values: `text`, `json`, `yaml`. Default: `text`.

## Exit Codes

* Return `0`: If no HIGH or CRITICAL issues are identified.
* Return `1`: If at least one HIGH or CRITICAL issue is present.
