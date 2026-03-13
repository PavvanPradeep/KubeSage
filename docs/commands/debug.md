# debug command

The `debug` command assists in diagnosing deployed workload failures within a live Kubernetes cluster using internal remediation logic.

## Usage

```bash
kubesage debug pod <pod-name> [flags]
kubesage debug deployment <deployment-name> [flags]
```

## Description

The command evaluates the selected resources by aggregating pod statuses, trailing container logs, referenced events, and pertinent node conditions. 

It executes intrinsic diagnostic logic for these recognized states:
* `CrashLoopBackOff`: Assesses historical container error logs for application-level panics or segmentation faults.
* `ImagePullBackOff`: Detects and clarifies image request anomalies distinguishing access restrictions from non-existent images.
* `OOMKilled`: Pinpoints container termination boundaries caused by system memory limits being superseded.
* `FailedScheduling`: Investigates conditions prohibiting pod deployments, such as strict node affinities or node resource exhaustion.
* `CreateContainerError`: Validates availability and cross-namespace consistency of correlated dependencies, primarily missing configuration maps and secrets.

If executed against a target deployment, the daemon isolates and analyzes all active pod instances corresponding to that parent deployment concurrently.

## Flags

* `--namespace`: Assigns the Kubernetes namespace to restrict target search scopes. Default: `default`.
* `--kubeconfig`: Path assigning the local cluster identity map for executing API interactions.
* `--remediate`: Synthesizes the determined root factor into selectable remediation solutions and pauses to accept a terminal approval interaction.
* `--auto-remediate`: Automatically leverages explicit execution approvals. Requires internal parameter boundary limits verified in `.kubesage.yaml` (`max_retries` and `cooldown_seconds`). 
* `--output-format`, `-o`: Determine the resulting output formatting logic pattern. Acceptable values: `text`, `json`, `yaml`. Default: `text`.
