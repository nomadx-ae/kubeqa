package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var healthCmd = &cobra.Command{
	Use:   "health",
	Short: "Cluster health scanning",
	Long:  "Scan your Kubernetes cluster across 8 health dimensions: resources, security, networking, storage, availability, observability, configuration, and cost.",
}

var healthScanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Run a health scan on the current cluster",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("kubeqa health scan")
		fmt.Println("==================")
		fmt.Println()
		fmt.Println("Connecting to cluster...")
		fmt.Println()
		fmt.Println("Health scanning is not yet implemented.")
		fmt.Println("Follow progress at: https://github.com/nomadx-ae/kubeqa")
		return nil
	},
}

var healthScoreCmd = &cobra.Command{
	Use:   "score",
	Short: "Show the last health score without re-scanning",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("No previous scan found. Run 'kubeqa health scan' first.")
		return nil
	},
}

func init() {
	healthCmd.AddCommand(healthScanCmd)
	healthCmd.AddCommand(healthScoreCmd)
	rootCmd.AddCommand(healthCmd)
}
