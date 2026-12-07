package handlers

import "testing"

func TestValidateDateRange(t *testing.T) {
	s, e, err := ValidateDateRange("2026-12-01", "2026-12-10")
	if err != nil {
		t.Fatalf("expected valid date range, got error: %v", err)
	}
	if s != "2026-12-01" || e != "2026-12-10" {
		t.Fatalf("unexpected dates: %s %s", s, e)
	}

	if _, _, err := ValidateDateRange("2026-12-10", "2026-12-01"); err == nil {
		t.Fatal("expected error when end_date < start_date")
	}

	if _, _, err := ValidateDateRange("01-12-2026", "2026-12-10"); err == nil {
		t.Fatal("expected error for invalid date format")
	}
}
