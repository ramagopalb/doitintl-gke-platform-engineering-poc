package cmd

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// ClusterHealthReport summarizes the health of a GKE cluster
type ClusterHealthReport struct {
	ClusterName     string
	NodePoolsTotal  int
	NodePoolsHealthy int
	SystemPodsTotal  int
	SystemPodsRunning int
	ArgoCDAppsTotal  int
	ArgoCDAppsSynced int
	NetworkPolicies  int
	IstioMTLS        string
	OverallStatus    string
	CheckDuration    time.Duration
}

func newHealthCmd() *cobra.Command {
	var clusterName, project, zone string
	var kubecontext string
	var verbose bool

	cmd := &cobra.Command{
		Use:   "health",
		Short: "Check GKE cluster health",
		Long: `Performs a comprehensive health check on a GKE cluster.

Checks:
  - Node pool health (all nodes Ready)
  - System pod health (kube-system, argocd, istio-system)
  - ArgoCD application sync status
  - Network policy count
  - Istio mTLS status

Example:
  platform-operator health --cluster my-cluster --project my-project`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runHealthCheck(cmd.Context(), clusterName, project, zone, kubecontext, verbose)
		},
	}

	cmd.Flags().StringVar(&clusterName, "cluster", "", "GKE cluster name (required)")
	cmd.Flags().StringVar(&project, "project", "", "GCP project ID (required)")
	cmd.Flags().StringVar(&zone, "zone", "", "GKE cluster zone/region (optional)")
	cmd.Flags().StringVar(&kubecontext, "context", "", "Kubernetes context name (defaults to current context)")
	cmd.Flags().BoolVar(&verbose, "verbose", false, "Show detailed output")
	cmd.MarkFlagRequired("cluster")
	cmd.MarkFlagRequired("project")

	return cmd
}

func runHealthCheck(ctx context.Context, clusterName, project, zone, kubecontext string, verbose bool) error {
	start := time.Now()
	report := &ClusterHealthReport{
		ClusterName: clusterName,
	}

	fmt.Printf("Checking cluster health: %s (project: %s)\n", clusterName, project)
	fmt.Println(strings.Repeat("=", 60))

	// Get kubeconfig if not using current context
	if kubecontext == "" {
		kubecontext = getClusterContext(clusterName, project)
	}

	// 1. Check node pools
	nodePools, healthyPools, err := checkNodePools(ctx, kubecontext, verbose)
	if err != nil {
		fmt.Printf("WARNING: Could not check node pools: %v\n", err)
	} else {
		report.NodePoolsTotal = nodePools
		report.NodePoolsHealthy = healthyPools
		status := "✓"
		if healthyPools < nodePools {
			status = "✗"
		}
		fmt.Printf("%s Node Pools:     %d/%d healthy\n", status, healthyPools, nodePools)
	}

	// 2. Check system pods
	totalPods, runningPods, err := checkSystemPods(ctx, kubecontext, verbose)
	if err != nil {
		fmt.Printf("WARNING: Could not check system pods: %v\n", err)
	} else {
		report.SystemPodsTotal = totalPods
		report.SystemPodsRunning = runningPods
		status := "✓"
		if runningPods < totalPods {
			status = "✗"
		}
		fmt.Printf("%s System Pods:    %d/%d running\n", status, runningPods, totalPods)
	}

	// 3. Check ArgoCD apps
	totalApps, syncedApps, err := checkArgoCDApps(ctx, kubecontext, verbose)
	if err != nil {
		fmt.Printf("WARNING: Could not check ArgoCD apps: %v\n", err)
	} else {
		report.ArgoCDAppsTotal = totalApps
		report.ArgoCDAppsSynced = syncedApps
		status := "✓"
		if syncedApps < totalApps {
			status = "✗"
		}
		fmt.Printf("%s ArgoCD Apps:    %d/%d synced\n", status, syncedApps, totalApps)
	}

	// 4. Check network policies
	netPolicies, err := checkNetworkPolicies(ctx, kubecontext)
	if err != nil {
		fmt.Printf("WARNING: Could not check network policies: %v\n", err)
	} else {
		report.NetworkPolicies = netPolicies
		fmt.Printf("✓ Network Policies: %d active\n", netPolicies)
	}

	// 5. Check Istio mTLS
	mtlsStatus, err := checkIstioMTLS(ctx, kubecontext)
	if err != nil {
		fmt.Printf("WARNING: Could not check Istio mTLS: %v\n", err)
	} else {
		report.IstioMTLS = mtlsStatus
		status := "✓"
		if mtlsStatus != "STRICT" {
			status = "⚠"
		}
		fmt.Printf("%s Istio mTLS:     %s\n", status, mtlsStatus)
	}

	report.CheckDuration = time.Since(start)

	// Determine overall status
	isHealthy := report.NodePoolsHealthy == report.NodePoolsTotal &&
		report.SystemPodsRunning == report.SystemPodsTotal &&
		report.ArgoCDAppsSynced == report.ArgoCDAppsTotal &&
		report.IstioMTLS == "STRICT"

	if isHealthy {
		report.OverallStatus = "HEALTHY"
	} else {
		report.OverallStatus = "DEGRADED"
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Overall Status: %s (checked in %s)\n", report.OverallStatus, report.CheckDuration.Round(time.Millisecond))

	if report.OverallStatus != "HEALTHY" {
		return fmt.Errorf("cluster %s is %s", clusterName, report.OverallStatus)
	}
	return nil
}

func getClusterContext(clusterName, project string) string {
	return fmt.Sprintf("gke_%s_europe-west2_%s", project, clusterName)
}

func checkNodePools(ctx context.Context, kubecontext string, verbose bool) (int, int, error) {
	out, err := kubectl(ctx, kubecontext, "get", "nodes",
		"-o", "jsonpath={range .items[*]}{.metadata.name},{.status.conditions[-1:].type},{.status.conditions[-1:].status}\\n{end}")
	if err != nil {
		return 0, 0, err
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	total := 0
	healthy := 0
	for _, line := range lines {
		if line == "" {
			continue
		}
		total++
		parts := strings.Split(line, ",")
		if len(parts) >= 3 && parts[1] == "Ready" && parts[2] == "True" {
			healthy++
		}
		if verbose {
			fmt.Printf("  Node: %s\n", line)
		}
	}
	return total, healthy, nil
}

func checkSystemPods(ctx context.Context, kubecontext string, verbose bool) (int, int, error) {
	namespaces := []string{"kube-system", "argocd", "istio-system", "monitoring"}
	total := 0
	running := 0

	for _, ns := range namespaces {
		out, err := kubectl(ctx, kubecontext, "get", "pods", "-n", ns,
			"-o", "jsonpath={range .items[*]}{.metadata.name},{.status.phase}\\n{end}")
		if err != nil {
			continue // Namespace may not exist
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")
		for _, line := range lines {
			if line == "" {
				continue
			}
			total++
			parts := strings.Split(line, ",")
			if len(parts) >= 2 && parts[1] == "Running" {
				running++
			}
		}
	}
	return total, running, nil
}

func checkArgoCDApps(ctx context.Context, kubecontext string, verbose bool) (int, int, error) {
	out, err := kubectl(ctx, kubecontext, "get", "applications", "-n", "argocd",
		"-o", "jsonpath={range .items[*]}{.metadata.name},{.status.sync.status},{.status.health.status}\\n{end}")
	if err != nil {
		return 0, 0, err
	}

	lines := strings.Split(strings.TrimSpace(out), "\n")
	total := 0
	synced := 0
	for _, line := range lines {
		if line == "" {
			continue
		}
		total++
		parts := strings.Split(line, ",")
		if len(parts) >= 3 && parts[1] == "Synced" && parts[2] == "Healthy" {
			synced++
		}
		if verbose {
			fmt.Printf("  ArgoCD App: %s\n", line)
		}
	}
	return total, synced, nil
}

func checkNetworkPolicies(ctx context.Context, kubecontext string) (int, error) {
	out, err := kubectl(ctx, kubecontext, "get", "networkpolicies", "--all-namespaces",
		"-o", "jsonpath={range .items[*]}{.metadata.name}\\n{end}")
	if err != nil {
		return 0, err
	}
	count := 0
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line != "" {
			count++
		}
	}
	return count, nil
}

func checkIstioMTLS(ctx context.Context, kubecontext string) (string, error) {
	out, err := kubectl(ctx, kubecontext, "get", "peerauthentication", "-n", "istio-system",
		"-o", "jsonpath={.items[0].spec.mtls.mode}")
	if err != nil {
		return "UNKNOWN", err
	}
	mode := strings.TrimSpace(out)
	if mode == "" {
		return "PERMISSIVE", nil
	}
	return mode, nil
}

// kubectl runs a kubectl command with the given context and arguments
func kubectl(ctx context.Context, kubecontext string, args ...string) (string, error) {
	cmdArgs := append([]string{"--context=" + kubecontext}, args...)
	out, err := exec.CommandContext(ctx, "kubectl", cmdArgs...).Output()
	if err != nil {
		return "", fmt.Errorf("kubectl %v: %w", args, err)
	}
	return string(out), nil
}
