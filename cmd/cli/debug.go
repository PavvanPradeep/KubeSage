package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"KubeSage/internal/remediation"
	"KubeSage/pkg/kube"
	"KubeSage/pkg/utils"
)

func debugCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "debug [pod|deployment] <name>",
		Short: "Diagnose runtime failures and suggest remediations",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			ns, _ := cmd.Flags().GetString("namespace")
			kubeconfig, _ := cmd.Flags().GetString("kubeconfig")
			doRemediate, _ := cmd.Flags().GetBool("remediate")
			autoRemediate, _ := cmd.Flags().GetBool("auto-remediate")
			format, _ := cmd.Flags().GetString("output-format")
			return runDebug(args[0], args[1], ns, kubeconfig, format, doRemediate, autoRemediate)
		},
	}
	cmd.Flags().String("namespace", "default", "Kubernetes namespace")
	cmd.Flags().String("kubeconfig", "", "Path to kubeconfig file")
	cmd.Flags().Bool("remediate", false, "Suggest remediations and prompt for confirmation")
	cmd.Flags().Bool("auto-remediate", false, "Automatically apply safe remediations")
	return cmd
}

func runDebug(resourceType, name, namespace, kubeconfig, format string, doRemediate, autoRemediate bool) error {
	ctx := context.Background()

	client, err := buildKubeClient(kubeconfig)
	if err != nil {
		return fmt.Errorf("connecting to cluster: %w", err)
	}

	switch strings.ToLower(resourceType) {
	case "pod":
		return debugSinglePod(ctx, client, namespace, name, format, doRemediate, autoRemediate)
	case "deployment":
		return debugDeployment(ctx, client, namespace, name, format, doRemediate, autoRemediate)
	default:
		return fmt.Errorf("unsupported resource type %q — use 'pod' or 'deployment'", resourceType)
	}
}

func debugSinglePod(
	ctx context.Context,
	client *kube.Client,
	namespace, podName, format string,
	doRemediate, autoRemediate bool,
) error {
	report, err := remediation.DebugPod(ctx, client, namespace, podName)
	if err != nil {
		return err
	}

	if err := utils.WriteOutput(format, report, func() { printDebugReport(report) }); err != nil {
		return err
	}

	if doRemediate || autoRemediate {
		return applyOrPromptRemediation(ctx, client, report, autoRemediate)
	}
	return nil
}

// debugDeployment lists all pods owned by the deployment and debugs the failing ones.
func debugDeployment(
	ctx context.Context,
	client *kube.Client,
	namespace, deployName, format string,
	doRemediate, autoRemediate bool,
) error {
	deploy, err := client.GetDeployment(ctx, namespace, deployName)
	if err != nil {
		return fmt.Errorf("get deployment %s/%s: %w", namespace, deployName, err)
	}

	selector := labels.Set(deploy.Spec.Selector.MatchLabels).String()
	pods, err := client.ListPods(ctx, namespace, metav1.ListOptions{LabelSelector: selector})
	if err != nil {
		return fmt.Errorf("list pods for deployment %s: %w", deployName, err)
	}

	anyFailing := false
	for _, pod := range pods {
		if podIsHealthy(pod) {
			continue
		}
		anyFailing = true
		if err := debugSinglePod(ctx, client, namespace, pod.Name, format, doRemediate, autoRemediate); err != nil {
			fmt.Fprintf(os.Stderr, "warning: debug pod %s: %v\n", pod.Name, err)
		}
		fmt.Println()
	}

	if !anyFailing {
		fmt.Printf("No failing pods found for deployment %s/%s\n", namespace, deployName)
	}
	return nil
}

// podIsHealthy returns true for pods that are Running and all containers are ready.
func podIsHealthy(pod corev1.Pod) bool {
	if pod.Status.Phase != corev1.PodRunning {
		return false
	}
	for _, cs := range pod.Status.ContainerStatuses {
		if !cs.Ready {
			return false
		}
	}
	return true
}

// applyOrPromptRemediation presents remediation options and applies them.
func applyOrPromptRemediation(
	ctx context.Context,
	client *kube.Client,
	report *remediation.DebugReport,
	autoApply bool,
) error {
	rems := remediation.SuggestRemediation(report)
	if len(rems) == 0 {
		fmt.Println("\nNo remediations available for this failure.")
		return nil
	}

	fmt.Println("\nSuggested Remediations:")
	for i, r := range rems {
		safeLabel := "REQUIRES APPROVAL"
		if r.Safe {
			safeLabel = "SAFE"
		}
		fmt.Printf("  %d. [%s] %s\n", i+1, safeLabel, r.Description)
	}

	cfg := remediation.RemediationConfig{
		MaxRetries:   globalCfg.Remediation.MaxRetries,
		CooldownSecs: globalCfg.Remediation.CooldownSeconds,
		AutoApprove:  true, // callers of ApplyRemediation have already obtained consent
	}
	remediator := remediation.NewRemediator(cfg)

	if autoApply {
		// Only apply actions marked as safe.
		appliedAny := false
		for _, r := range rems {
			if !r.Safe {
				continue
			}
			if err := remediator.ApplyRemediation(ctx, client, r); err != nil {
				fmt.Fprintf(os.Stderr, "remediation failed: %v\n", err)
			} else {
				fmt.Printf("Applied: %s\n", r.Description)
				appliedAny = true
			}
		}
		
		// List manual intervention actions that weren't applied
		if !appliedAny {
			fmt.Println("\nNo safe remediations available - manual intervention required:")
		} else {
			fmt.Println("\nAdditional manual intervention may be required:")
		}
		
		for _, r := range rems {
			if !r.Safe {
				fmt.Printf("  - %s\n", r.Description)
			}
		}
		
		return nil
	}

	// Interactive prompt.
	fmt.Print("\nApply remediation? [")
	for i := range rems {
		if i > 0 {
			fmt.Print("/")
		}
		fmt.Print(i + 1)
	}
	fmt.Print("/skip]: ")

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return nil
	}
	choice := strings.TrimSpace(scanner.Text())
	if strings.EqualFold(choice, "skip") || choice == "" {
		fmt.Println("Skipped.")
		return nil
	}

	var idx int
	if _, err := fmt.Sscanf(choice, "%d", &idx); err != nil || idx < 1 || idx > len(rems) {
		fmt.Fprintln(os.Stderr, "invalid choice")
		return nil
	}

	selected := rems[idx-1]
	
	// Check if this is a manual intervention action
	if selected.Action == remediation.ActionManualIntervention || selected.Action == remediation.ActionActionProfile {
		fmt.Printf("Manual action noted: %s\n", selected.Description)
		fmt.Println("Please implement the suggested fix manually, then recreate the pod if needed.")
		return nil
	}
	
	if err := remediator.ApplyRemediation(ctx, client, selected); err != nil {
		return fmt.Errorf("apply remediation: %w", err)
	}
	fmt.Printf("Applied: %s\n", selected.Description)
	return nil
}

func printDebugReport(report *remediation.DebugReport) {
	fmt.Printf("Debug Report: pod/%s\n", report.PodName)
	fmt.Printf("Namespace: %s\n", report.Namespace)
	fmt.Printf("\nRoot Cause: %s\n", report.RootCause)

	if len(report.Evidence) > 0 {
		fmt.Println("\nEvidence:")
		for _, e := range report.Evidence {
			fmt.Printf("  - %s\n", e)
		}
	}

	if len(report.Suggestions) > 0 {
		fmt.Println("\nSuggestions:")
		for _, s := range report.Suggestions {
			fmt.Printf("  - %s\n", s)
		}
	}
}

// buildKubeClient creates a kube client from an explicit path or env/default resolution.
func buildKubeClient(kubeconfig string) (*kube.Client, error) {
	if kubeconfig != "" {
		return kube.NewClient(kubeconfig)
	}
	return kube.NewClientFromFlags()
}
