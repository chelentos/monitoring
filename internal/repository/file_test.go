package repository

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	models "github.com/chelentos/monitoring/internal/model"
)

func TestLoadStorage(t *testing.T) {
	const snapshot = `[{"id":"requests","type":"counter","delta":3},{"id":"temperature","type":"gauge","value":2.5}]`

	tests := []struct {
		name        string
		restore     bool
		contents    string
		wantMetrics bool
		wantError   bool
	}{
		{name: "restore disabled with existing snapshot", contents: snapshot},
		{name: "restore disabled with invalid snapshot", contents: "["},
		{name: "missing snapshot", restore: true},
		{name: "valid snapshot", restore: true, contents: snapshot, wantMetrics: true},
		{name: "invalid snapshot", restore: true, contents: "[", wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "metrics.json")
			if tt.contents != "" {
				if err := os.WriteFile(path, []byte(tt.contents), 0600); err != nil {
					t.Fatal(err)
				}
			}

			storage, err := LoadStorage(path, tt.restore)
			if tt.wantError {
				if err == nil {
					t.Fatal("LoadStorage succeeded with invalid JSON")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !tt.wantMetrics {
				if metrics := storage.Snapshot(); len(metrics) != 0 {
					t.Fatalf("expected empty storage, got %v", metrics)
				}
				return
			}
			if got, ok := storage.GetCounter("requests"); !ok || got != 3 {
				t.Errorf("GetCounter(requests) = %d, %t; want 3, true", got, ok)
			}
			if got, ok := storage.GetGauge("temperature"); !ok || got != 2.5 {
				t.Errorf("GetGauge(temperature) = %g, %t; want 2.5, true", got, ok)
			}
		})
	}
}

func TestSaveToFileConcurrent(t *testing.T) {
	const writers = 32
	path := filepath.Join(t.TempDir(), "metrics.json")
	start := make(chan struct{})
	results := make(chan error, writers)
	for version := range writers {
		go func() {
			<-start
			gauge, counter := float64(version), int64(version)
			results <- SaveToFile(path, []models.Metrics{
				{ID: "version", MType: models.Gauge, Value: &gauge},
				{ID: "version", MType: models.Counter, Delta: &counter},
			})
		}()
	}
	close(start)
	for range writers {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(data) {
		t.Fatalf("expected one complete JSON document, got %q", data)
	}

	storage, err := LoadStorage(path, true)
	if err != nil {
		t.Fatal(err)
	}
	gauge, hasGauge := storage.GetGauge("version")
	counter, hasCounter := storage.GetCounter("version")
	if !hasGauge || !hasCounter || gauge != float64(counter) {
		t.Fatalf("expected one complete snapshot, got gauge=%g (%t), counter=%d (%t)", gauge, hasGauge, counter, hasCounter)
	}
}

func TestSaveToFileCleansUpAfterFailedRename(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "metrics.json")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := SaveToFile(path, nil); err == nil {
		t.Fatal("expected renaming the snapshot over a directory to fail")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "metrics.json" || !entries[0].IsDir() {
		t.Fatalf("unexpected directory contents after failed rename: %v", entries)
	}
}
