package dashboard

import "testing"

// Placeholder so CI has a test to run until #4 lands.
func TestPlaceholder(t *testing.T) {}

// Deliberately failing: proves branch protection blocks a red PR (#2). Do not merge.
func TestDeliberateFailure(t *testing.T) { t.Fatal("deliberate failure") }
