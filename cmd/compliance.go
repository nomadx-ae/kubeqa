package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var complianceCmd = &cobra.Command{
	Use:   "compliance",
	Short: "Compliance auditing",
	Long:  "Audit your Kubernetes cluster against compliance frameworks: CIS Benchmarks, NSA/CISA, SOC 2, HIPAA, PCI DSS, NESA, and NCA.",
}

var complianceAuditCmd = &cobra.Command{
	Use:   "audit",
	Short: "Run a compliance audit",
	RunE: func(cmd *cobra.Command, args []string) error {
		framework, _ := cmd.Flags().GetString("framework")
		fmt.Printf("kubeqa compliance audit --framework %s\n", framework)
		fmt.Println("========================================")
		fmt.Println()
		fmt.Println("Compliance auditing is not yet implemented.")
		fmt.Println("Follow progress at: https://github.com/nomadx-ae/kubeqa")
		return nil
	},
}

var complianceListCmd = &cobra.Command{
	Use:   "list-frameworks",
	Short: "List available compliance frameworks",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Available compliance frameworks:")
		fmt.Println()
		fmt.Println("  cis-1.8       CIS Kubernetes Benchmark v1.8         (142 controls)")
		fmt.Println("  cis-eks-1.4   CIS EKS Benchmark v1.4                (98 controls)")
		fmt.Println("  cis-aks-1.2   CIS AKS Benchmark v1.2                (87 controls)")
		fmt.Println("  cis-gke-1.5   CIS GKE Benchmark v1.5                (91 controls)")
		fmt.Println("  nsa-cisa      NSA/CISA Kubernetes Hardening Guide    (64 controls)")
		fmt.Println("  pss           Pod Security Standards                  (28 controls)")
		fmt.Println("  soc2          SOC 2 Type II K8s Controls             (56 controls)")
		fmt.Println("  hipaa         HIPAA Technical Safeguards              (48 controls)")
		fmt.Println("  pci-dss       PCI DSS v4.0 Container Controls       (71 controls)")
		fmt.Println("  nesa          NESA (UAE) K8s Controls                 (38 controls)")
		fmt.Println("  nca-ecc       NCA ECC (Saudi) Cloud Controls         (42 controls)")
	},
}

func init() {
	complianceAuditCmd.Flags().String("framework", "cis-1.8", "compliance framework to audit against")
	complianceAuditCmd.Flags().Bool("evidence", false, "include evidence artifacts in report")

	complianceCmd.AddCommand(complianceAuditCmd)
	complianceCmd.AddCommand(complianceListCmd)
	rootCmd.AddCommand(complianceCmd)
}
