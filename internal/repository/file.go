package repository

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	models "github.com/chelentos/monitoring/internal/model"
)

func SaveToFile(path string, metrics []models.Metrics) error {
	data, err := json.Marshal(metrics)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".metrics-*.tmp")
	if err != nil {
		return err
	}

	defer os.Remove(tmp.Name())

	_, err = tmp.Write(data)
	if err != nil {
		tmp.Close()
		return err
	}

	err = tmp.Close()
	if err != nil {
		return err
	}

	return os.Rename(tmp.Name(), path)
}

func ReadFromFile(path string) ([]models.Metrics, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	metrics := []models.Metrics{}

	if err := json.NewDecoder(file).Decode(&metrics); err != nil {
		return nil, err
	}

	return metrics, nil
}

func LoadStorage(path string, restore bool) (*MemStorage, error) {
	if restore {
		initMetrics, err := ReadFromFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}

		return InitMemStorage(initMetrics), nil
	}

	return InitMemStorage(nil), nil
}
