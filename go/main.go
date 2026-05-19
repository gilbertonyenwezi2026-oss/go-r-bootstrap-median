package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"
)

type Result struct {
	Distribution     string
	N                int
	BootstrapSamples int
	SEMedian         float64
	RuntimeSeconds   float64
	MemoryMB         float64
}

func main() {
	logFile, err := os.Create("logs/go_run.log")
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	log.SetOutput(logFile)

	bootstrapSamples := 1000
	seed := int64(431)

	cases := []struct {
		FilePath     string
		Distribution string
	}{
		{"data/normal_data.csv", "Normal"},
		{"data/positive_skew_data.csv", "Positive Skew"},
		{"data/negative_skew_data.csv", "Negative Skew"},
	}

	results := make([]Result, 0, len(cases))

	for _, testCase := range cases {
		values, err := ReadCSVValues(testCase.FilePath)
		if err != nil {
			log.Fatal(err)
		}

		var memBefore runtime.MemStats
		var memAfter runtime.MemStats

		runtime.ReadMemStats(&memBefore)

		start := time.Now()
		seMedian := BootstrapMedianSE(values, bootstrapSamples, seed)
		elapsed := time.Since(start).Seconds()

		runtime.ReadMemStats(&memAfter)

		memoryUsedMB := float64(memAfter.TotalAlloc-memBefore.TotalAlloc) / 1024 / 1024

		result := Result{
			Distribution:     testCase.Distribution,
			N:                len(values),
			BootstrapSamples: bootstrapSamples,
			SEMedian:         seMedian,
			RuntimeSeconds:   elapsed,
			MemoryMB:         memoryUsedMB,
		}

		results = append(results, result)

		log.Printf(
			"Distribution=%s n=%d B=%d SE_Median=%.6f Runtime=%.6f MemoryMB=%.4f",
			result.Distribution,
			result.N,
			result.BootstrapSamples,
			result.SEMedian,
			result.RuntimeSeconds,
			result.MemoryMB,
		)
	}

	err = WriteResults("results/go_results.csv", results)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Go bootstrap median analysis completed successfully.")
}

func WriteResults(filePath string, results []Result) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"distribution",
		"n",
		"bootstrap_samples",
		"se_median",
		"runtime_seconds",
		"memory_mb",
	}

	if err := writer.Write(header); err != nil {
		return err
	}

	for _, result := range results {
		row := []string{
			result.Distribution,
			fmt.Sprintf("%d", result.N),
			fmt.Sprintf("%d", result.BootstrapSamples),
			fmt.Sprintf("%.6f", result.SEMedian),
			fmt.Sprintf("%.6f", result.RuntimeSeconds),
			fmt.Sprintf("%.4f", result.MemoryMB),
		}

		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}
