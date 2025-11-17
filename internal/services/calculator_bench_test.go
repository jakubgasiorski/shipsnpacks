package services

import (
	"testing"

	"shipsnpacks/internal/models"
)

func benchmarkCalculatorSolve(b *testing.B, quantity uint64, packs []models.PackSize) {
	calc := NewCalculator()
	for i := 0; i < b.N; i++ {
		if _, err := calc.Solve(quantity, packs); err != nil {
			b.Fatalf("solve failed: %v", err)
		}
	}
}

func BenchmarkCalculatorExactDense(b *testing.B) {
	packs := []models.PackSize{
		{ID: 1, Label: "P5", Size: 5},
		{ID: 2, Label: "P10", Size: 10},
		{ID: 3, Label: "P20", Size: 20},
		{ID: 4, Label: "P25", Size: 25},
		{ID: 5, Label: "P40", Size: 40},
	}
	benchmarkCalculatorSolve(b, 985, packs)
}

func BenchmarkCalculatorExactSparse(b *testing.B) {
	packs := []models.PackSize{
		{ID: 1, Label: "S", Size: 13},
		{ID: 2, Label: "M", Size: 37},
		{ID: 3, Label: "L", Size: 71},
		{ID: 4, Label: "XL", Size: 83},
	}
	benchmarkCalculatorSolve(b, 1957, packs)
}

func BenchmarkCalculatorHeuristic(b *testing.B) {
	packs := []models.PackSize{
		{ID: 1, Label: "Mini", Size: 128},
		{ID: 2, Label: "Regular", Size: 320},
		{ID: 3, Label: "Large", Size: 640},
		{ID: 4, Label: "XL", Size: 1024},
	}
	benchmarkCalculatorSolve(b, exactSolveThreshold+4096, packs)
}
