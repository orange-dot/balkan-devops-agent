package engine

import "testing"

func TestSeverityAtOrAbove(t *testing.T) {
	tests := []struct {
		name      string
		severity  Severity
		threshold Severity
		want      bool
	}{
		{name: "high blocks medium", severity: SeverityHigh, threshold: SeverityMedium, want: true},
		{name: "medium does not block high", severity: SeverityMedium, threshold: SeverityHigh, want: false},
		{name: "critical blocks critical", severity: SeverityCritical, threshold: SeverityCritical, want: true},
		{name: "never never blocks", severity: SeverityCritical, threshold: SeverityNever, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.severity.AtOrAbove(tt.threshold); got != tt.want {
				t.Fatalf("AtOrAbove() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseSeverityThreshold(t *testing.T) {
	got, err := ParseSeverityThreshold("HIGH")
	if err != nil {
		t.Fatalf("ParseSeverityThreshold() error = %v", err)
	}
	if got != SeverityHigh {
		t.Fatalf("ParseSeverityThreshold() = %q, want %q", got, SeverityHigh)
	}

	if _, err := ParseSeverityThreshold("urgent"); err == nil {
		t.Fatal("ParseSeverityThreshold() expected error")
	}
}
