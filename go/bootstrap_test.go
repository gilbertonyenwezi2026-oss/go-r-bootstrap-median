package main

import "testing"

func TestMedianOddLength(t *testing.T) {
	values := []float64{5, 1, 3}
	result := Median(values)

	if result != 3 {
		t.Fatalf("expected median 3, got %f", result)
	}
}

func TestMedianEvenLength(t *testing.T) {
	values := []float64{4, 1, 2, 3}
	result := Median(values)

	if result != 2.5 {
		t.Fatalf("expected median 2.5, got %f", result)
	}
}

func TestStandardDeviationPositive(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5}
	result := StandardDeviation(values)

	if result <= 0 {
		t.Fatalf("expected positive standard deviation, got %f", result)
	}
}

func TestBootstrapMedianSEReturnsPositiveValue(t *testing.T) {
	values := []float64{90, 95, 100, 105, 110, 115, 120}
	result := BootstrapMedianSE(values, 100, 431)

	if result <= 0 {
		t.Fatalf("expected positive bootstrap standard error, got %f", result)
	}
}

func TestBootstrapReproducibility(t *testing.T) {
	values := []float64{90, 95, 100, 105, 110, 115, 120}

	resultOne := BootstrapMedianSE(values, 100, 431)
	resultTwo := BootstrapMedianSE(values, 100, 431)

	if resultOne != resultTwo {
		t.Fatalf("expected reproducible result, got %f and %f", resultOne, resultTwo)
	}
}
