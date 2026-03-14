package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var gateCmd = &cobra.Command{
	Use:   "gate",
	Short: "Deployment quality gates",
	Long:  "Validate Kubernetes manifests and Helm charts before deployment. Block bad deployments in CI/CD pipelines.",
}

var gateCheckCmd = &cobra.Command{
	Use:   "check [path]",
	Short: "Validate manifests against gate policies",
	Long: `Validate Kubernetes manifests or Helm charts against gate policies.

Examples:
  kubeqa gate check ./k8s/manifests/
  kubeqa gate check ./helm/my-chart/ --fail-on high
  kubeqa gate check -f deployment.yaml --policy production.yaml`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]
		failOn, _ := cmd.Flags().GetString("fail-on")
		fmt.Printf("kubeqa gate check %s --fail-on %s\n", path, failOn)
		fmt.Println("=====================================")
		fmt.Println()
		fmt.Println("Deployment gates are not yet implemented.")
		fmt.Println("Follow progress at: https://github.com/nomadx-ae/kubeqa")
		return nil
	},
}

func init() {
	gateCheckCmd.Flags().String("fail-on", "high", "minimum severity to fail: critical, high, medium, low")
	gateCheckCmd.Flags().String("policy", "", "path to gate policy file")
	gateCheckCmd.Flags().StringP("file", "f", "", "path to manifest file (alternative to positional arg)")

	gateCmd.AddCommand(gateCheckCmd)
	rootCmd.AddCommand(gateCmd)
}
