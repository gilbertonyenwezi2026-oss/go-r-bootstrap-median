package main

import (
	"math/rand"
	"testing"
)

func BenchmarkBootstrapMedianSE(b *testing.B) {
	rng := rand.New(rand.NewSource(431))

	values := make([]float64, 10000)

	for i := range values {
		values[i] = rng.NormFloat64()*10 + 100
	}

	for i := 0; i < b.N; i++ {
		BootstrapMedianSE(values, 1000, 431)
	}
}
