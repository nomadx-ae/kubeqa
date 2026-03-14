package chaos

import (
	"context"
	"time"

	"k8s.io/client-go/kubernetes"
)

// ExperimentType identifies the type of chaos experiment.
type ExperimentType string

const (
	PodFailure       ExperimentType = "pod-failure"
	NetworkLatency   ExperimentType = "network-latency"
	NetworkPartition ExperimentType = "network-partition"
	NodeDrain        ExperimentType = "node-drain"
	CPUStress        ExperimentType = "cpu-stress"
	MemoryStress     ExperimentType = "memory-stress"
	DNSFailure       ExperimentType = "dns-failure"
	DiskPressure     ExperimentType = "disk-pressure"
)

// ExperimentConfig holds configuration for a chaos experiment.
type ExperimentConfig struct {
	Type      ExperimentType `json:"type"`
	Namespace string         `json:"namespace"`
	Target    string         `json:"target,omitempty"`
	Duration  time.Duration  `json:"duration"`
	Count     int            `json:"count"`
	DryRun    bool           `json:"dry_run"`
}

// ExperimentResult holds the result of a chaos experiment.
type ExperimentResult struct {
	Type            ExperimentType `json:"type"`
	Status          string         `json:"status"` // "passed", "failed", "aborted"
	RecoveryTime    time.Duration  `json:"recovery_time"`
	SteadyStatePre  bool           `json:"steady_state_pre"`
	SteadyStatePost bool           `json:"steady_state_post"`
	AffectedPods    int            `json:"affected_pods"`
	ResilienceScore int            `json:"resilience_score"` // 0-5
	Summary         string         `json:"summary"`
}

// Runner is the interface for running chaos experiments.
type Runner interface {
	Run(ctx context.Context, client *kubernetes.Clientset, config ExperimentConfig) (*ExperimentResult, error)
	ListExperiments() []ExperimentType
}
