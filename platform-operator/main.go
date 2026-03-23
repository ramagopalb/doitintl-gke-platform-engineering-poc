// Platform Operator CLI — DoiT International GKE Platform Engineering POC
//
// A Go CLI tool for GKE cluster health checks, ArgoCD sync validation,
// and automated node group scaling decisions.
//
// Usage:
//   ./platform-operator health  --cluster my-cluster --project my-project
//   ./platform-operator sync    --argocd-url https://argocd.example.com --token $TOKEN
//   ./platform-operator scale   --cluster my-cluster --pool default-pool --nodes 5

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "platform-operator",
	Short: "DoiT Platform Operator — GKE cluster health, ArgoCD sync, and node scaling",
	Long: `Platform Operator CLI for the DoiT International GKE platform.

Provides commands for:
  - Cluster health checks (node pools, system pods, network policies, Istio)
  - ArgoCD application sync validation
  - Node pool scaling decisions`,
}

func main() {
	rootCmd.AddCommand(newHealthCmd())
	rootCmd.AddCommand(newSyncCmd())
	rootCmd.AddCommand(newScaleCmd())

	if err := rootCmd.ExecuteContext(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
