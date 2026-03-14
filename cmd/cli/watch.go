package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/labels"

	runtimemonitor "KubeSage/controllers/runtime-monitor"
	"KubeSage/internal/remediation"
	"KubeSage/pkg/kube"
)

func watchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Continuously watch a namespace for pod failures and optionally remediate",
		RunE: func(cmd *cobra.Command, args []string) error {
			ns, _ := cmd.Flags().GetString("namespace")
			deployment, _ := cmd.Flags().GetString("deployment")
			kubeconfig, _ := cmd.Flags().GetString("kubeconfig")
			doRemediate, _ := cmd.Flags().GetBool("remediate")
			autoRemediate, _ := cmd.Flags().GetBool("auto-remediate")
			return runWatch(ns, deployment, kubeconfig, doRemediate, autoRemediate)
		},
	}
	cmd.Flags().String("namespace", "default", "Kubernetes namespace to watch")
	cmd.Flags().String("deployment", "", "Scope watch to pods of this deployment")
	cmd.Flags().String("kubeconfig", "", "Path to kubeconfig file")
	cmd.Flags().Bool("remediate", false, "Interactively prompt per failure")
	cmd.Flags().Bool("auto-remediate", false, "Auto-apply safe remediations")
	return cmd
}

func runWatch(namespace, deployment, kubeconfig string, doRemediate, autoRemediate bool) error {
	client, err := buildKubeClient(kubeconfig)
	if err != nil {
		return fmt.Errorf("connecting to cluster: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Resolve deployment label selector if scoping is requested.
	var deploySelector labels.Set
	if deployment != "" {
		deploy, err := client.GetDeployment(ctx, namespace, deployment)
		if err != nil {
			return fmt.Errorf("get deployment %s/%s: %w", namespace, deployment, err)
		}
		deploySelector = labels.Set(deploy.Spec.Selector.MatchLabels)
	}

	fmt.Printf("Watching namespace %q for pod failures (press Ctrl+C to stop)...\n", namespace)
	if deployment != "" {
		fmt.Printf("Scoped to deployment: %s\n", deployment)
	}

	handler := buildWatchHandler(ctx, client, deployment, deploySelector, doRemediate, autoRemediate)

	err = runtimemonitor.NewMonitor(client, namespace, handler).Start(ctx)
	if err == context.Canceled {
		fmt.Println("\nWatch stopped.")
		return nil
	}
	return err
}

// buildWatchHandler returns an EventHandler that debugs and optionally remediates each failure.
func buildWatchHandler(
	ctx context.Context,
	client *kube.Client,
	deployment string,
	deploySelector labels.Set,
	doRemediate, autoRemediate bool,
) runtimemonitor.EventHandler {
	var promptMu sync.Mutex

	return func(event runtimemonitor.FailureEvent) {
		// Filter by deployment if requested.
		if deployment != "" && !podBelongsToDeployment(ctx, client, event.Namespace, event.PodName, deploySelector) {
			return
		}

		slog.Info("pod failure detected",
			"pod", event.PodName,
			"namespace", event.Namespace,
			"state", event.State,
		)

		fmt.Printf("[%s] pod/%s in %q entered state %s\n",
			event.Timestamp.Format("15:04:05"),
			event.PodName,
			event.Namespace,
			event.State,
		)

		// DebugPod is read-only API; run it outside the lock for concurrency.
		report, err := remediation.DebugPod(ctx, client, event.Namespace, event.PodName)
		if err != nil {
			slog.Warn("debug pod failed", "pod", event.PodName, "err", err)
			report = &remediation.DebugReport{
				PodName:   event.PodName,
				Namespace: event.Namespace,
				RootCause: string(event.State),
			}
		}

		promptMu.Lock()
		defer promptMu.Unlock()

		printDebugReport(report)

		if doRemediate || autoRemediate {
			if err := applyOrPromptRemediation(ctx, client, report, autoRemediate); err != nil {
				slog.Warn("remediation failed", "pod", event.PodName, "err", err)
			}
		}

		fmt.Println()
	}
}

// podBelongsToDeployment reports whether the pod's labels match the deployment selector.
func podBelongsToDeployment(ctx context.Context, client *kube.Client, namespace, podName string, selector labels.Set) bool {
	pod, err := client.GetPod(ctx, namespace, podName)
	if err != nil {
		return false
	}
	return selector.AsSelector().Matches(labels.Set(pod.Labels))
}
