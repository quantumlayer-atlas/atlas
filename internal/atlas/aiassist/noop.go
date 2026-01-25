package aiassist

import (
	"context"
)

// NoopGenerator is a no-operation implementation of BriefGenerator.
// It returns empty briefs and is used when AI assistance is disabled.
type NoopGenerator struct{}

// NewNoopGenerator creates a new no-op brief generator.
func NewNoopGenerator() *NoopGenerator {
	return &NoopGenerator{}
}

// GenerateApprovalBrief returns an empty brief (AI disabled).
func (n *NoopGenerator) GenerateApprovalBrief(_ context.Context, _ *BriefContext) *BriefResult {
	return &BriefResult{
		Brief:     "",
		Generated: false,
	}
}

// IsEnabled returns false (AI is disabled).
func (n *NoopGenerator) IsEnabled() bool {
	return false
}

// Provider returns "noop".
func (n *NoopGenerator) Provider() string {
	return "noop"
}

// Ensure NoopGenerator implements BriefGenerator.
var _ BriefGenerator = (*NoopGenerator)(nil)
