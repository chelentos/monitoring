package repository

import (
	"encoding/json"
	"os"

	models "github.com/chelentos/monitoring/internal/model"
)

func SaveToFile(path string, metrics []models.Metrics) error {
	data, err := json.Marshal(metrics)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0666)
}

func ReadFromFile(path string) ([]models.Metrics, error) {
	file, err := os.OpenFile(path, os.O_RDONLY, 0666)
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
