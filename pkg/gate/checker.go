package gate

// Severity for gate violations.
type Severity string

const (
	SevCritical Severity = "critical"
	SevHigh     Severity = "high"
	SevMedium   Severity = "medium"
	SevLow      Severity = "low"
)

// Violation represents a single gate policy violation.
type Violation struct {
	RuleID       string   `json:"rule_id"`
	Severity     Severity `json:"severity"`
	ResourceKind string   `json:"resource_kind"`
	ResourceName string   `json:"resource_name"`
	Namespace    string   `json:"namespace,omitempty"`
	Message      string   `json:"message"`
	Suggestion   string   `json:"suggestion,omitempty"`
}

// GateResult holds the result of a deployment gate evaluation.
type GateResult struct {
	TotalRules int         `json:"total_rules"`
	Passed     int         `json:"passed"`
	Failed     int         `json:"failed"`
	Warned     int         `json:"warned"`
	Verdict    string      `json:"verdict"` // "pass" or "fail"
	Violations []Violation `json:"violations"`
}

// Checker is the interface for deployment gate checking.
type Checker interface {
	Check(path string, policyPath string, failOn Severity) (*GateResult, error)
}
