package skills

import (
	"context"
)

// Reviewer is a code reviewer skill.	ype Reviewer struct{}

// NewReviewer creates a new code reviewer.
func NewReviewer() *Reviewer {
	return &Reviewer{}
}

// Review reviews a diff.
func (r *Reviewer) Review(ctx context.Context, diff string) (string, error) {
	// TODO: Implement code review logic.
	return "", nil
}
