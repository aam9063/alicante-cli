package store

import "testing"

// S2, T3: job_status_history keeps the observed state history of a job call.
func TestJobStatusHistoryAppendsAndReads(t *testing.T) {
	db := openTestDB(t)

	statuses := []JobStatusRow{
		{JobYear: 2025, Nconv: "2025/34", Status: "convocatoria", ObservedAt: "2025-03-01T09:00:00+01:00"},
		{JobYear: 2025, Nconv: "2025/34", Status: "listado_admitidos", ObservedAt: "2025-04-01T09:00:00+01:00"},
		{JobYear: 2025, Nconv: "2025/34", Status: "listado_definitivo", ObservedAt: "2025-05-01T09:00:00+01:00"},
	}
	for _, s := range statuses {
		if err := db.AppendJobStatus(s); err != nil {
			t.Fatalf("AppendJobStatus(%s): %v", s.Status, err)
		}
	}

	got, err := db.JobStatusHistory(2025, "2025/34")
	if err != nil {
		t.Fatalf("JobStatusHistory: %v", err)
	}
	if len(got) != len(statuses) {
		t.Fatalf("len(history) = %d, want %d", len(got), len(statuses))
	}
	for i, s := range statuses {
		if got[i] != s {
			t.Errorf("history[%d] = %+v, want %+v", i, got[i], s)
		}
	}

	// Appending the same observation twice does not duplicate the row.
	if err := db.AppendJobStatus(statuses[2]); err != nil {
		t.Fatalf("AppendJobStatus duplicate: %v", err)
	}
	got, err = db.JobStatusHistory(2025, "2025/34")
	if err != nil {
		t.Fatalf("JobStatusHistory after duplicate append: %v", err)
	}
	if len(got) != len(statuses) {
		t.Errorf("len(history) after duplicate = %d, want %d", len(got), len(statuses))
	}

	other, err := db.JobStatusHistory(2024, "2025/34")
	if err != nil {
		t.Fatalf("JobStatusHistory(2024): %v", err)
	}
	if len(other) != 0 {
		t.Errorf("history for another year = %+v, want empty", other)
	}
}
