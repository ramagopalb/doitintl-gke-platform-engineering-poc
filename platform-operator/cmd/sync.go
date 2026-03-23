package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// ArgoCDApp represents an ArgoCD application status
type ArgoCDApp struct {
	Metadata struct {
		Name string `json:"name"`
	} `json:"metadata"`
	Status struct {
		Sync struct {
			Status string `json:"status"`
		} `json:"sync"`
		Health struct {
			Status string `json:"status"`
		} `json:"health"`
		ReconciledAt string `json:"reconciledAt"`
	} `json:"status"`
}

type ArgoCDAppList struct {
	Items []ArgoCDApp `json:"items"`
}

func newSyncCmd() *cobra.Command {
	var argocdURL, token string
	var failOnDegraded bool
	var timeout int

	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Validate ArgoCD application sync status",
		Long: `Checks all ArgoCD applications and validates they are Synced and Healthy.

Connects to the ArgoCD API server and reports on application states.
Exits with code 1 if any applications are OutOfSync or Degraded.

Example:
  platform-operator sync --argocd-url https://argocd.example.com --token $ARGOCD_TOKEN`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runSyncCheck(cmd.Context(), argocdURL, token, failOnDegraded, time.Duration(timeout)*time.Second)
		},
	}

	cmd.Flags().StringVar(&argocdURL, "argocd-url", "", "ArgoCD server URL (required)")
	cmd.Flags().StringVar(&token, "token", "", "ArgoCD API token (required)")
	cmd.Flags().BoolVar(&failOnDegraded, "fail-on-degraded", true, "Exit with error if any apps are degraded")
	cmd.Flags().IntVar(&timeout, "timeout", 30, "HTTP timeout in seconds")
	cmd.MarkFlagRequired("argocd-url")
	cmd.MarkFlagRequired("token")

	return cmd
}

func runSyncCheck(ctx context.Context, argocdURL, token string, failOnDegraded bool, timeout time.Duration) error {
	fmt.Printf("Validating ArgoCD sync status: %s\n", argocdURL)
	fmt.Println(strings.Repeat("=", 60))

	apps, err := fetchArgoCDApps(ctx, argocdURL, token, timeout)
	if err != nil {
		return fmt.Errorf("failed to fetch ArgoCD apps: %w", err)
	}

	if len(apps) == 0 {
		fmt.Println("No ArgoCD applications found.")
		return nil
	}

	synced := 0
	degraded := 0
	outOfSync := 0

	for _, app := range apps {
		syncStatus := app.Status.Sync.Status
		healthStatus := app.Status.Health.Status

		var icon string
		switch {
		case syncStatus == "Synced" && healthStatus == "Healthy":
			icon = "✓"
			synced++
		case healthStatus == "Degraded":
			icon = "✗"
			degraded++
		case syncStatus == "OutOfSync":
			icon = "⚠"
			outOfSync++
		default:
			icon = "?"
		}

		fmt.Printf("%s %s  sync=%s  health=%s\n", icon, app.Metadata.Name, syncStatus, healthStatus)
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("Summary: %d/%d synced, %d out-of-sync, %d degraded\n",
		synced, len(apps), outOfSync, degraded)

	if failOnDegraded && (degraded > 0 || outOfSync > 0) {
		return fmt.Errorf("%d apps degraded, %d apps out-of-sync — action required", degraded, outOfSync)
	}
	return nil
}

func fetchArgoCDApps(ctx context.Context, argocdURL, token string, timeout time.Duration) ([]ArgoCDApp, error) {
	client := &http.Client{Timeout: timeout}

	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/api/v1/applications", strings.TrimRight(argocdURL, "/")), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ArgoCD API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ArgoCD API returned status %d", resp.StatusCode)
	}

	var appList ArgoCDAppList
	if err := json.NewDecoder(resp.Body).Decode(&appList); err != nil {
		return nil, fmt.Errorf("failed to decode ArgoCD response: %w", err)
	}

	return appList.Items, nil
}
