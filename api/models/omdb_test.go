package models

import "testing"

func TestOMDBShortYearsAndEmptySeasons(t *testing.T) {
	for _, year := range []string{"", "N/A", "20", "2024", "2024-2026"} {
		got := (OMDBSearch{Search: []OMDBResult{{Year: year}}}).Results()
		if len(got.Results) != 1 {
			t.Fatalf("year %q: missing result", year)
		}
		if year == "2024-2026" && got.Results[0].Year != 2024 {
			t.Fatalf("range year not preserved: %+v", got)
		}
	}
	got := (OMDBSeason{Season: "1"}).GetSeason("tt123")
	if got.Nr != 1 || got.Year != 0 || len(got.Episodes) != 0 {
		t.Fatalf("unexpected empty season: %+v", got)
	}
}
