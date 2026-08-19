package pkg

import "testing"

// Regression guard for the 2026-08-19 UAT incident: a CHART artifact whose
// Chart.yaml lacks name/version produced entries[""] in index.yaml; captain's
// helm unmarshal left the embedded *chart.Metadata nil and its
// IndexFile.SortEntries panicked (ChartVersions.Less nil deref), crash-looping
// the whole captain process. createIndex must never emit such entries.
func TestCreateIndexSkipsEntriesWithoutMetadata(t *testing.T) {
	objects := []HelmOCIConfig{
		{Name: "good", Version: "1.0.0", Digest: "sha256:good"},
		{Digest: "sha256:empty-both"},                     // aiops case: zero metadata
		{Version: "2.0.0", Digest: "sha256:no-name"},      // name missing
		{Name: "noversion", Digest: "sha256:no-version"},
	}

	index := createIndex(objects)

	for _, bad := range []string{"", "noname", "noversion"} {
		if _, ok := index.Entries[bad]; ok {
			t.Errorf("Entries[%q] leaked into index — captain would panic in SortEntries", bad)
		}
	}
	if got := len(index.Entries["good"]); got != 1 {
		t.Errorf("good chart lost: entries = %v", index.Entries)
	}
}
