package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Address         string
	QCLimit         float64
	SolverTolerance float64
	MaxIterations   int
	UncertaintyRuns int
	QueueSize       int
	WorkerCount     int
	RequestBurst    int
	RequestWindow   time.Duration
}

func Load() Config {
	return Config{
		Address:         stringValue("ISOTOPE_ADDR", "127.0.0.1:8090"),
		QCLimit:         floatValue("ISOTOPE_QC_LIMIT", 0.08),
		SolverTolerance: floatValue("ISOTOPE_SOLVER_TOLERANCE", 0.0001),
		MaxIterations:   intValue("ISOTOPE_MAX_ITERATIONS", 140),
		UncertaintyRuns: intValue("ISOTOPE_UNCERTAINTY_RUNS", 24),
		QueueSize:       intValue("ISOTOPE_QUEUE_SIZE", 32),
		WorkerCount:     intValue("ISOTOPE_WORKERS", 2),
		RequestBurst:    intValue("ISOTOPE_REQUEST_BURST", 40),
		RequestWindow:   time.Duration(intValue("ISOTOPE_REQUEST_WINDOW_SECONDS", 30)) * time.Second,
	}
}

func stringValue(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func floatValue(key string, fallback float64) float64 {
	value, err := strconv.ParseFloat(os.Getenv(key), 64)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func intValue(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func (c Config) Validate() bool {
	return c.Address != "" && c.QCLimit > 0 && c.SolverTolerance > 0 && c.MaxIterations > 10 && c.UncertaintyRuns > 4 && c.QueueSize > 0 && c.WorkerCount > 0 && c.RequestBurst > 0 && c.RequestWindow > 0
}

func (c Config) SolverBudget() int {
	if c.MaxIterations < 20 {
		return 20
	}
	return c.MaxIterations
}

func (c Config) UncertaintyBudget() int {
	if c.UncertaintyRuns < 8 {
		return 8
	}
	return c.UncertaintyRuns
}
