package core

import "context"

// Agent represents the autonomous unit of work in the SAPP system.
type Agent interface {
    // Run executes the main loop of the agent.
    Run(ctx context.Context, input string) (Outcome, error)
    // Plan allows the agent to return its intended steps without executing them.
    Plan(ctx context.Context, input string) ([]string, error)
}

type Outcome struct {
    Success bool
    Result  string
    Audit   []string // Forensic trail for the "Red Team" audit.
}
