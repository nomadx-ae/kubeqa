package compliance

import (
	"context"

	"k8s.io/client-go/kubernetes"
)

// Framework represents a compliance framework.
type Framework struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Version      string `json:"version"`
	ControlCount int    `json:"control_count"`
}

// ControlStatus represents the result of a single control check.
type ControlStatus string

const (
	StatusPass   ControlStatus = "pass"
	StatusFail   ControlStatus = "fail"
	StatusManual ControlStatus = "manual"
	StatusNA     ControlStatus = "not_applicable"
)

// ControlResult holds the result of checking a single compliance control.
type ControlResult struct {
	ControlID    string        `json:"control_id"`
	Title        string        `json:"title"`
	Status       ControlStatus `json:"status"`
	Severity     string        `json:"severity"`
	ResourceKind string        `json:"resource_kind,omitempty"`
	ResourceName string        `json:"resource_name,omitempty"`
	Namespace    string        `json:"namespace,omitempty"`
	Evidence     string        `json:"evidence,omitempty"`
	Remediation  string        `json:"remediation,omitempty"`
}

// AuditResult holds the complete compliance audit result.
type AuditResult struct {
	Framework     Framework       `json:"framework"`
	TotalControls int             `json:"total_controls"`
	Passed        int             `json:"passed"`
	Failed        int             `json:"failed"`
	Manual        int             `json:"manual"`
	NotApplicable int             `json:"not_applicable"`
	PassRate      float64         `json:"pass_rate"`
	Controls      []ControlResult `json:"controls"`
}

// Auditor is the interface for compliance auditing.
type Auditor interface {
	Audit(ctx context.Context, client *kubernetes.Clientset, frameworkID string, namespace string) (*AuditResult, error)
	ListFrameworks() []Framework
}
