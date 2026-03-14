package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	version    = "0.1.0-dev"
	kubeconfig string
	context    string
	namespace  string
	output     string
	verbose    bool
)

var rootCmd = &cobra.Command{
	Use:   "kubeqa",
	Short: "Open-source Kubernetes QA platform",
	Long: `kubeqa is an open-source Kubernetes QA platform that combines
cluster health scanning, chaos engineering, compliance auditing,
and deployment gates into a single CLI.

Documentation: https://docs.kubernetes.qa
GitHub:        https://github.com/nomadx-ae/kubeqa`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&kubeconfig, "kubeconfig", "", "path to kubeconfig file (default: ~/.kube/config)")
	rootCmd.PersistentFlags().StringVarP(&context, "context", "c", "", "kubernetes context to use")
	rootCmd.PersistentFlags().StringVarP(&namespace, "namespace", "n", "", "target namespace (default: all)")
	rootCmd.PersistentFlags().StringVarP(&output, "output", "o", "table", "output format: table, json, yaml, wide")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")

	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print kubeqa version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("kubeqa version %s\n", version)
	},
}
