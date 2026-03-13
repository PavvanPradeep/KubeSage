# KubeSage Architectural Overview

KubeSage is an AI-assisted Kubernetes reliability platform. It analyzes manifests, evaluates cluster state, predicts deployment risks, and remediates configuration and runtime failures.

## Core Components

The platform operates across three layers:
1. Manifest Layer: Analyzes static Kubernetes YAML configuration.
2. Cluster Context Layer: Evaluates live cluster resources and available capacity.
3. Runtime Behavior Layer: Monitors pod states, logs, metrics, and events.

### Major Modules

* Manifest Parser: Parses multi-document YAML into structured objects.
* Manifest Analyzer: Performs static analysis against defined rules to detect invalid schema, deprecated API versions, missing fields, and unsafe configurations.
* Dependency Graph Builder: Maps relationships between Kubernetes resources (e.g., Ingress -> Service -> Deployment -> ConfigMap).
* Cluster Context Analyzer: Inspects the live cluster state, including namespace existence, resource quotas, node capacities, and secrets.
* Risk Prediction Engine: Aggregates static issues, broken dependencies, and cluster context failures to calculate deployment risk scores.
* AI Manifest Fix Engine: Interacts with supported LLMs to generate corrected YAML based on detected issues.
* Runtime Monitoring Controller: Watches deployed pods and events to detect failure states such as `CrashLoopBackOff` and `OOMKilled`.
* Runtime Debug Engine: Analyzes pod statuses, container logs, and node conditions to provide root causes and remediation suggestions.
* Auto-Remediation Engine: Evaluates debug reports and automatically applies safe fixes based on user configuration.
