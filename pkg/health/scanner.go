package health

import (
	"context"

	"k8s.io/client-go/kubernetes"
)

// Dimension represents one of the 8 health dimensions.
type Dimension string

const (
	DimResources     Dimension = "resources"
	DimSecurity      Dimension = "security"
	DimNetworking    Dimension = "networking"
	DimStorage       Dimension = "storage"
	DimAvailability  Dimension = "availability"
	DimObservability Dimension = "observability"
	DimConfiguration Dimension = "configuration"
	DimCost          Dimension = "cost"
)

// AllDimensions returns all 8 health dimensions.
func AllDimensions() []Dimension {
	return []Dimension{
		DimResources, DimSecurity, DimNetworking, DimStorage,
		DimAvailability, DimObservability, DimConfiguration, DimCost,
	}
}

// Severity represents finding severity.
type Severity string

const (
	SevCritical Severity = "critical"
	SevHigh     Severity = "high"
	SevMedium   Severity = "medium"
	SevLow      Severity = "low"
	SevInfo     Severity = "info"
)

// Finding represents a single health check finding.
type Finding struct {
	ID           string    `json:"id"`
	Dimension    Dimension `json:"dimension"`
	Severity     Severity  `json:"severity"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	ResourceKind string    `json:"resource_kind"`
	ResourceName string    `json:"resource_name"`
	Namespace    string    `json:"namespace,omitempty"`
	Remediation  string    `json:"remediation,omitempty"`
}

// DimensionScore holds the score for a single dimension.
type DimensionScore struct {
	Dimension Dimension `json:"dimension"`
	Score     int       `json:"score"`
	Findings  []Finding `json:"findings"`
}

// ScanResult holds the complete health scan result.
type ScanResult struct {
	OverallScore    int              `json:"overall_score"`
	DimensionScores []DimensionScore `json:"dimension_scores"`
	TotalFindings   int              `json:"total_findings"`
	Critical        int              `json:"critical"`
	High            int              `json:"high"`
	Medium          int              `json:"medium"`
	Low             int              `json:"low"`
	Info            int              `json:"info"`
}

// Scanner is the interface for health scanning.
type Scanner interface {
	Scan(ctx context.Context, client *kubernetes.Clientset, namespace string) (*ScanResult, error)
}
