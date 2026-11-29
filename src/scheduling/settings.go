package scheduling

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type settingsFile struct {
	CollectionInterval string `json:"collection_interval"`
}

func LoadInterval(path string) (time.Duration, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read schedule settings: %w", err)
	}

	var settings settingsFile
	if err := json.Unmarshal(data, &settings); err != nil {
		return 0, fmt.Errorf("decode schedule settings: %w", err)
	}
	return parseInterval(settings.CollectionInterval)
}

func SaveInterval(path, value string) error {
	interval, err := parseInterval(value)
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil { // rwx
		return fmt.Errorf("create schedule settings directory: %w", err)
	}

	file, err := os.CreateTemp(dir, ".schedule-*")
	if err != nil {
		return fmt.Errorf("create temporary schedule settings: %w", err)
	}
	defer os.Remove(file.Name())

	settings := settingsFile{CollectionInterval: interval.String()}
	writeErr := json.NewEncoder(file).Encode(settings)
	closeErr := file.Close()
	if writeErr != nil {
		return fmt.Errorf("write schedule settings: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close schedule settings: %w", closeErr)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("replace schedule settings: %w", err)
	}
	return nil
}

func parseInterval(value string) (time.Duration, error) {
	interval, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid collection interval %q (examples: 30m, 2h)", value)
	}
	if interval <= 0 {
		return 0, errors.New("collection interval must be greater than zero")
	}
	return interval, nil
}
