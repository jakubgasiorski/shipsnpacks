package services

import (
	"sync"
	"testing"

	"shipsnpacks/internal/models"
)

func TestCalculatorRaceSafety(t *testing.T) {
	t.Parallel()
	calc := NewCalculator()
	packs := []models.PackSize{
		{ID: 1, Label: "A", Size: 11},
		{ID: 2, Label: "B", Size: 23},
		{ID: 3, Label: "C", Size: 37},
		{ID: 4, Label: "D", Size: 43},
	}

	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		q := uint64(100 + i)
		wg.Add(1)
		go func(quantity uint64) {
			defer wg.Done()
			if _, err := calc.Solve(quantity, packs); err != nil {
				t.Errorf("unexpected error for quantity %d: %v", quantity, err)
			}
		}(q)
	}
	wg.Wait()
}
