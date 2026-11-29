package scheduling

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveAndLoadInterval(t *testing.T) {
	path := filepath.Join(t.TempDir(), "feedcore", "schedule.json")

	for _, input := range []struct {
		value string
		want  time.Duration
	}{
		{value: "30m", want: 30 * time.Minute},
		{value: "1h15m", want: 75 * time.Minute},
	} {
		if err := SaveInterval(path, input.value); err != nil {
			t.Fatal(err)
		}
		got, err := LoadInterval(path)
		if err != nil {
			t.Fatal(err)
		}
		if got != input.want {
			t.Errorf("saved %q, loaded %v, want %v", input.value, got, input.want)
		}
	}
}

func TestInvalidIntervalLeavesSavedValueIntact(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schedule.json")
	if err := SaveInterval(path, "30m"); err != nil {
		t.Fatal(err)
	}

	for _, input := range []string{"", "0s", "-5m", "30", "invalid"} {
		if err := SaveInterval(path, input); err == nil {
			t.Errorf("saved invalid interval %q", input)
		}
	}
	got, err := LoadInterval(path)
	if err != nil || got != 30*time.Minute {
		t.Fatalf("loaded (%v, %v), want (30m, nil)", got, err)
	}
}

func TestLoadIntervalReportsMissingFile(t *testing.T) {
	_, err := LoadInterval(filepath.Join(t.TempDir(), "schedule.json"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got %v, want missing file error", err)
	}
}

func TestLoadIntervalRejectsInvalidSettings(t *testing.T) {
	for _, content := range []string{
		`{}`,
		`{"collection_interval": "0s"}`,
		`{"collection_interval":`,
	} {
		path := filepath.Join(t.TempDir(), "schedule.json")
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadInterval(path); err == nil {
			t.Errorf("loaded invalid settings %q", content)
		}
	}
}
