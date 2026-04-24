package handlers

import (
	"encoding/json"
	"testing"
)

func TestDateOnlyUnmarshalJSON(t *testing.T) {
	var dto recurrenceDTO
	payload := []byte(`{"type":"specific_dates","specific_dates":["2026-04-25","2026-04-28"]}`)
	if err := json.Unmarshal(payload, &dto); err != nil {
		t.Fatal(err)
	}
	if len(dto.SpecificDates) != 2 {
		t.Fatalf("expected 2 dates, got %d", len(dto.SpecificDates))
	}
	if got := dto.SpecificDates[0].Format("2006-01-02"); got != "2026-04-25" {
		t.Fatalf("unexpected first date: %s", got)
	}
}