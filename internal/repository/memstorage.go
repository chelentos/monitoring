package repository

import (
	"maps"

	models "github.com/chelentos/monitoring/internal/model"
)

type MemStorage struct {
	gauges   map[string]float64
	counters map[string]int64
}

func InitMemStorage(initMetrics []models.Metrics) *MemStorage {
	memStorage := MemStorage{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}

	if len(initMetrics) > 0 {
		for _, m := range initMetrics {
			if m.MType == models.Counter && m.Delta != nil {
				memStorage.counters[m.ID] = int64(*m.Delta)
			} else if m.MType == models.Gauge && m.Value != nil {
				memStorage.gauges[m.ID] = float64(*m.Value)
			}
		}
	}

	return &memStorage
}

func (s *MemStorage) GetGauge(name string) (float64, bool) {
	value, ok := s.gauges[name]
	return value, ok
}

func (s *MemStorage) GetGauges() map[string]float64 {
	return maps.Clone(s.gauges)
}

func (s *MemStorage) SetGauge(name string, value float64) {
	s.gauges[name] = value
}

func (s *MemStorage) GetCounter(name string) (int64, bool) {
	value, ok := s.counters[name]
	return value, ok
}

func (s *MemStorage) GetCounters() map[string]int64 {
	return maps.Clone(s.counters)
}

func (s *MemStorage) AddCounter(name string, value int64) {
	s.counters[name] += value
}

func (s *MemStorage) Snapshot() []models.Metrics {
	metrics := []models.Metrics{}

	for name, value := range s.GetGauges() {
		metrics = append(metrics, models.Metrics{
			ID:    name,
			MType: models.Gauge,
			Value: &value,
		})
	}

	for name, value := range s.GetCounters() {
		metrics = append(metrics, models.Metrics{
			ID:    name,
			MType: models.Counter,
			Delta: &value,
		})
	}

	return metrics
}
