# watch command

The `watch` command continuously monitors a namespace for pod failures and optionally remediates them as they occur, wiring the Monitor → Debugger → Remediator pipeline into a long-running process.

## Usage

```bash
kubesage watch [flags]
```

## Description

`watch` opens a shared informer against the target namespace and reacts to pod failure events in real time. For each failure detected:

1. The failure is logged with the pod name, state, and timestamp.
2. `DebugPod` is called to collect container logs, events, and node conditions and produce a root-cause report.
3. The report is printed to stdout.
4. If `--remediate` or `--auto-remediate` is set, remediations are applied per the same logic used by the `debug` command.

The watcher deduplicates events per pod+state on a 2-minute cooldown, so the same failure will not trigger repeated debug cycles within that window.

Press **Ctrl+C** (or send `SIGTERM`) to stop the watcher.

### Failure states detected

- `CrashLoopBackOff` — detected via container waiting state or `BackOff` event
- `ImagePullBackOff` / `ErrImagePull` — detected via container waiting state or `Failed` pull event
- `OOMKilled` — detected via current or last terminated container state
- `FailedScheduling` — detected via `Unschedulable` pod condition
- `CreateContainerError` / `CreateContainerConfigError` — detected via container waiting state

## Flags

| Flag | Default | Description |
|---|---|---|
| `--namespace` | `default` | Kubernetes namespace to watch |
| `--deployment` | _(empty)_ | Scope watch to pods of a specific deployment |
| `--kubeconfig` | _(empty)_ | Path to kubeconfig file (falls back to `KUBECONFIG` env var then `~/.kube/config`) |
| `--remediate` | `false` | Print suggested remediations and prompt for confirmation on each failure |
| `--auto-remediate` | `false` | Automatically apply safe remediations (pod restarts) without prompting |

## Examples

Watch the `production` namespace for any pod failure:

```bash
kubesage watch --namespace production
```

Watch only the pods belonging to the `api-server` deployment and auto-remediate:

```bash
kubesage watch --namespace production --deployment api-server --auto-remediate
```

Use a custom kubeconfig and interactively remediate each failure:

```bash
kubesage watch --namespace staging --kubeconfig ~/.kube/staging.yaml --remediate
```

## Concurrency model

`DebugPod` (read-only API calls) runs outside the output lock, so multiple failures can be diagnosed in parallel. Output printing and interactive prompts are serialised with a mutex to prevent interleaved output.

## Notes

- `--remediate` reads from stdin; use `--auto-remediate` in non-interactive environments such as CI or scripts.
- Remediation limits (`max_retries`, `cooldown_seconds`) are read from `.kubesage.yaml` if present.
- A 2-minute per-pod-per-state cooldown is enforced by the monitor independently of the remediation cooldown.
