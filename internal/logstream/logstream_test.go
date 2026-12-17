package logstream

import "testing"

func TestLatestRunReturnsContentAfterLastRunMarker(t *testing.T) {
	content := "old\n" + RunStartPrefix + "2026-09-30T01:00:00Z" + RunStartSuffix + "\nfirst\n\n" +
		RunStartPrefix + "2026-09-30T02:00:00Z" + RunStartSuffix + "\nlatest\n"
	want := RunStartPrefix + "2026-09-30T02:00:00Z" + RunStartSuffix + "\nlatest\n"

	if got := LatestRun(content); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestLatestRunKeepsLegacyLogsWithoutMarker(t *testing.T) {
	content := "legacy\nlogs\n"
	if got := LatestRun(content); got != content {
		t.Fatalf("got %q, want %q", got, content)
	}
}

func TestLatestRunIgnoresMarkerTextInsideLogLine(t *testing.T) {
	content := "message mentions " + RunStartPrefix + "but is not a marker\n"
	if got := LatestRun(content); got != content {
		t.Fatalf("got %q, want %q", got, content)
	}
}
