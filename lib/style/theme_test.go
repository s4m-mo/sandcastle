package style

import (
	"testing"

	"charm.land/lipgloss/v2"
)

func TestStyleColors(t *testing.T) {
	if Error != lipgloss.BrightRed {
		t.Fatalf("expected Error to be BrightRed, got %v", Error)
	}
	if Info != lipgloss.BrightBlue {
		t.Fatalf("expected Info to be BrightBlue, got %v", Info)
	}
	if Debug != lipgloss.BrightGreen {
		t.Fatalf("expected Debug to be BrightGreen, got %v", Debug)
	}
	if Warning != lipgloss.BrightYellow {
		t.Fatalf("expected Warning to be BrightYellow, got %v", Warning)
	}
}
