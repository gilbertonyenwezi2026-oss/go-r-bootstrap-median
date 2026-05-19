package main

import (
	"encoding/csv"
	"errors"
	"math"
	"math/rand"
	"os"
	"sort"
	"strconv"
)

func ReadCSVValues(filePath string) ([]float64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, errors.New("CSV file must contain a header and at least one data row")
	}

	values := make([]float64, 0, len(records)-1)

	for i := 1; i < len(records); i++ {
		value, err := strconv.ParseFloat(records[i][0], 64)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}

	return values, nil
}

func Median(values []float64) float64 {
	n := len(values)

	sorted := make([]float64, n)
	copy(sorted, values)

	sort.Float64s(sorted)

	mid := n / 2

	if n%2 == 1 {
		return sorted[mid]
	}

	return (sorted[mid-1] + sorted[mid]) / 2
}

func StandardDeviation(values []float64) float64 {
	n := len(values)

	if n < 2 {
		return 0
	}

	var sum float64
	for _, value := range values {
		sum += value
	}

	mean := sum / float64(n)

	var squaredDiffs float64
	for _, value := range values {
		diff := value - mean
		squaredDiffs += diff * diff
	}

	return math.Sqrt(squaredDiffs / float64(n-1))
}

func BootstrapMedianSE(values []float64, bootstrapSamples int, seed int64) float64 {
	n := len(values)

	rng := rand.New(rand.NewSource(seed))

	medians := make([]float64, bootstrapSamples)
	sample := make([]float64, n)

	for b := 0; b < bootstrapSamples; b++ {
		for i := 0; i < n; i++ {
			randomIndex := rng.Intn(n)
			sample[i] = values[randomIndex]
		}

		medians[b] = Median(sample)
	}

	return StandardDeviation(medians)
}
