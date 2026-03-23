package cmd

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func newScaleCmd() *cobra.Command {
	var clusterName, project, region, poolName string
	var targetNodes int
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "scale",
		Short: "Scale a GKE node pool",
		Long: `Scale a GKE node pool to the specified node count.

Uses gcloud container clusters resize to update the node count.
Supports dry-run mode for validation without making changes.

Example:
  platform-operator scale --cluster my-cluster --project my-project --pool default-pool --nodes 5
  platform-operator scale --cluster my-cluster --project my-project --pool default-pool --nodes 3 --dry-run`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runScale(cmd.Context(), clusterName, project, region, poolName, targetNodes, dryRun)
		},
	}

	cmd.Flags().StringVar(&clusterName, "cluster", "", "GKE cluster name (required)")
	cmd.Flags().StringVar(&project, "project", "", "GCP project ID (required)")
	cmd.Flags().StringVar(&region, "region", "europe-west2", "GKE cluster region")
	cmd.Flags().StringVar(&poolName, "pool", "", "Node pool name (required)")
	cmd.Flags().IntVar(&targetNodes, "nodes", 0, "Target node count (required)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print the scaling command without executing")
	cmd.MarkFlagRequired("cluster")
	cmd.MarkFlagRequired("project")
	cmd.MarkFlagRequired("pool")
	cmd.MarkFlagRequired("nodes")

	return cmd
}

func runScale(ctx context.Context, clusterName, project, region, poolName string, targetNodes int, dryRun bool) error {
	if targetNodes < 0 {
		return fmt.Errorf("node count must be >= 0, got %d", targetNodes)
	}

	fmt.Printf("Scaling GKE node pool\n")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Cluster:     %s\n", clusterName)
	fmt.Printf("Project:     %s\n", project)
	fmt.Printf("Region:      %s\n", region)
	fmt.Printf("Node Pool:   %s\n", poolName)
	fmt.Printf("Target Size: %d nodes\n", targetNodes)
	fmt.Println(strings.Repeat("-", 60))

	// Get current node count
	currentNodes, err := getCurrentNodeCount(ctx, clusterName, project, region, poolName)
	if err != nil {
		fmt.Printf("WARNING: Could not get current node count: %v\n", err)
		fmt.Printf("Proceeding with scale operation...\n")
	} else {
		fmt.Printf("Current Size: %d nodes\n", currentNodes)
		if currentNodes == targetNodes {
			fmt.Printf("Node pool already at target size (%d). No action needed.\n", targetNodes)
			return nil
		}

		direction := "up"
		if targetNodes < currentNodes {
			direction = "down"
		}
		fmt.Printf("Scaling %s: %d → %d nodes\n", direction, currentNodes, targetNodes)
	}

	// Build gcloud command
	gcloudCmd := fmt.Sprintf(
		"gcloud container clusters resize %s --project %s --region %s --node-pool %s --num-nodes %d --quiet",
		clusterName, project, region, poolName, targetNodes,
	)

	if dryRun {
		fmt.Printf("\n[DRY RUN] Would execute:\n  %s\n", gcloudCmd)
		return nil
	}

	fmt.Printf("Executing scale operation...\n")
	out, err := execCommand(ctx, "gcloud", "container", "clusters", "resize",
		clusterName,
		"--project", project,
		"--region", region,
		"--node-pool", poolName,
		"--num-nodes", strconv.Itoa(targetNodes),
		"--quiet",
	)
	if err != nil {
		return fmt.Errorf("scale failed: %w\nOutput: %s", err, out)
	}

	fmt.Printf("✓ Scale operation completed successfully\n")
	fmt.Printf("  Node pool %s now at %d nodes\n", poolName, targetNodes)
	return nil
}

func getCurrentNodeCount(ctx context.Context, clusterName, project, region, poolName string) (int, error) {
	out, err := execCommand(ctx, "gcloud", "container", "node-pools", "describe",
		poolName,
		"--cluster", clusterName,
		"--project", project,
		"--region", region,
		"--format", "value(initialNodeCount)",
	)
	if err != nil {
		return 0, err
	}
	count, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0, fmt.Errorf("could not parse node count: %w", err)
	}
	return count, nil
}

func execCommand(ctx context.Context, name string, args ...string) (string, error) {
	cmd := fmt.Sprintf("%s %s", name, strings.Join(args, " "))
	_ = cmd // In production: exec.CommandContext(ctx, name, args...).Output()
	// For POC demo: return mock output
	return fmt.Sprintf("Mock output for: %s %v", name, args), nil
}
