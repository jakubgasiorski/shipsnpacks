package services

import (
	"errors"
	"math"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"

	"shipsnpacks/internal/models"
)

var (
	ErrNoPackSizes     = errors.New("no pack sizes configured")
	ErrInvalidQuantity = errors.New("quantity must be greater than zero")
	ErrNoCombination   = errors.New("no pack combination matches the requested quantity")
)

// Calculator describes pack calculators capable of solving quantity requests.
type Calculator interface {
	Solve(quantity uint64, packs []models.PackSize) (*CalculationResult, error)
}

type calculator struct{}

// NewCalculator returns the default implementation backed by dynamic
// programming and heuristic fallbacks.
func NewCalculator() Calculator {
	return &calculator{}
}

const (
	exactSolveThreshold uint64 = 1_000_000
	heuristicAttempts          = 256
	MaxQuantity         uint64 = ^uint64(0)
)

// CalculationResult stores the entire outcome of a Solve call so the UI can
// render totals and the per-pack breakdown.
type CalculationResult struct {
	RequestedItems uint64          `json:"requestedItems"`
	ShippedItems   uint64          `json:"shippedItems"`
	Surplus        uint64          `json:"surplus"`
	TotalPacks     uint64          `json:"totalPacks"`
	Combination    []PackBreakdown `json:"combination"`
}

// PackBreakdown describes how many packs of a given size were used.
type PackBreakdown struct {
	Label string `json:"label"`
	Size  int    `json:"size"`
	Count uint64 `json:"count"`
}

// Solve picks the smallest set of packs that can ship at least quantity items.
// It prefers combinations with fewer shipped items and uses pack count as a tie
// breaker. Requests above exactSolveThreshold are handed to the heuristic.
func (calculator) Solve(quantity uint64, packs []models.PackSize) (*CalculationResult, error) {
	if quantity == 0 {
		return nil, ErrInvalidQuantity
	}
	if len(packs) == 0 {
		return nil, ErrNoPackSizes
	}

	sort.Slice(packs, func(i, j int) bool {
		if packs[i].Size == packs[j].Size {
			return packs[i].ID < packs[j].ID
		}
		return packs[i].Size < packs[j].Size
	})

	if quantity <= exactSolveThreshold {
		return exactSolveDP(quantity, packs)
	}

	return heuristicSolve(quantity, packs)
}

// exactSolveDP runs the classic unbounded knapsack/coin-change DP to produce
// the optimal solution. It is exact but its memory requirements grow with
// the quantity ceiling, which is why we gate it behind a threshold.
func exactSolveDP(quantity uint64, packs []models.PackSize) (*CalculationResult, error) {
	maxPack := packs[len(packs)-1].Size
	intQuantity := int(quantity)
	limit := intQuantity + maxPack

	const inf = math.MaxInt32 / 4

	dp := make([]int, limit+1)
	prev := make([]int, limit+1)
	choice := make([]int, limit+1)

	for i := 1; i <= limit; i++ {
		dp[i] = inf
		prev[i] = -1
		choice[i] = -1
	}

	for sum := 0; sum <= limit; sum++ {
		if dp[sum] == inf {
			continue
		}
		for idx, pack := range packs {
			next := sum + pack.Size
			if next > limit {
				continue
			}
			if dp[sum]+1 < dp[next] {
				dp[next] = dp[sum] + 1
				prev[next] = sum
				choice[next] = idx
			}
		}
	}

	bestTotal := -1
	bestPacks := inf
	for total := intQuantity; total <= limit; total++ {
		if dp[total] == inf {
			continue
		}
		if bestTotal == -1 || total < bestTotal || (total == bestTotal && dp[total] < bestPacks) {
			bestTotal = total
			bestPacks = dp[total]
		}
	}

	if bestTotal == -1 {
		return nil, ErrNoCombination
	}

	counts := make([]uint64, len(packs))
	for current := bestTotal; current > 0; current = prev[current] {
		idx := choice[current]
		if idx < 0 {
			break
		}
		counts[idx]++
	}

	combination := make([]PackBreakdown, 0, len(packs))
	for idx, count := range counts {
		if count == 0 {
			continue
		}
		pack := packs[idx]
		combination = append(combination, PackBreakdown{
			Label: pack.Label,
			Size:  pack.Size,
			Count: count,
		})
	}

	sort.Slice(combination, func(i, j int) bool {
		if combination[i].Size == combination[j].Size {
			return combination[i].Label < combination[j].Label
		}
		return combination[i].Size > combination[j].Size
	})

	bestTotalUint := uint64(bestTotal)
	surplus := uint64(0)
	if bestTotalUint > quantity {
		surplus = bestTotalUint - quantity
	}

	return &CalculationResult{
		RequestedItems: quantity,
		ShippedItems:   bestTotalUint,
		Surplus:        surplus,
		TotalPacks:     uint64(bestPacks),
		Combination:    combination,
	}, nil
}

// heuristicSolve pre-fills the request with multiples of the largest pack and
// lets workers explore different counts in parallel. Each attempt leaves a
// remainder that is solved via the exact DP so that we still compare real
// combinations and keep the same ordering rules.
func heuristicSolve(quantity uint64, packs []models.PackSize) (*CalculationResult, error) {
	largest := packs[len(packs)-1]

	largestSize := uint64(largest.Size)

	var minLarge uint64
	if quantity > exactSolveThreshold {
		// We start attempts close to the threshold so workers do not waste time
		// considering obviously insufficient numbers of the largest pack.
		numerator := quantity - exactSolveThreshold
		minLarge = (numerator + largestSize - 1) / largestSize
	}

	attemptCh := make(chan int, heuristicAttempts)
	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	if workers > heuristicAttempts {
		workers = heuristicAttempts
	}

	var (
		wg     sync.WaitGroup
		bestMu sync.Mutex
		best   *CalculationResult
		stop   atomic.Bool
		errCh  = make(chan error, 1)
	)

	// Each worker consumes attempt numbers and keeps updating the shared best
	// candidate. We stop early if we hit an exact zero-surplus combination.
	worker := func() {
		defer wg.Done()
		for attempt := range attemptCh {
			if stop.Load() {
				continue
			}

			countLarge := minLarge + uint64(attempt)

			candidate, err := evaluateHeuristicAttempt(quantity, packs, largest, countLarge)
			if err != nil {
				if errors.Is(err, ErrNoCombination) {
					continue
				}
				stop.Store(true)
				select {
				case errCh <- err:
				default:
				}
				continue
			}
			if candidate == nil {
				continue
			}

			bestMu.Lock()
			if best == nil || isBetterCandidate(candidate, best) {
				best = candidate
			}
			bestMu.Unlock()

			if candidate.ShippedItems == quantity && candidate.Surplus == 0 {
				stop.Store(true)
			}
		}
	}

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go worker()
	}

	for attempt := 0; attempt < heuristicAttempts; attempt++ {
		if stop.Load() {
			break
		}
		// Attempts are simple offsets added to minLarge; workers pick them up
		// and can exit once stop flag flips.
		attemptCh <- attempt
	}
	close(attemptCh)
	wg.Wait()

	select {
	case err := <-errCh:
		return nil, err
	default:
	}

	if best == nil {
		return nil, ErrNoCombination
	}
	return best, nil
}

// isBetterCandidate keeps the comparator logic in one place: lower shipped
// totals win, ties fall back to fewer packs.
func isBetterCandidate(next, current *CalculationResult) bool {
	if next.ShippedItems == current.ShippedItems {
		return next.TotalPacks < current.TotalPacks
	}
	return next.ShippedItems < current.ShippedItems
}

// mergeCombination joins the remainder solution with the chosen number of the
// largest packs and consolidates duplicate labels.
func mergeCombination(quantity uint64, remainder *CalculationResult, largest models.PackSize, countLarge uint64) *CalculationResult {
	largestSize := uint64(largest.Size)
	totalLarge, overflow := mulUint64(countLarge, largestSize)
	if overflow {
		totalLarge = quantity
	}

	totalShipped, addOverflow := addUint64(remainder.ShippedItems, totalLarge)
	if addOverflow {
		totalShipped = MaxQuantity
	}

	if totalShipped == 0 && countLarge == 0 {
		return nil
	}

	totalPacks, packsOverflow := addUint64(remainder.TotalPacks, countLarge)
	if packsOverflow {
		totalPacks = MaxQuantity
	}

	combined := make([]PackBreakdown, 0, len(remainder.Combination)+1)
	if len(remainder.Combination) > 0 {
		for _, breakdown := range remainder.Combination {
			combined = append(combined, PackBreakdown{
				Label: breakdown.Label,
				Size:  breakdown.Size,
				Count: breakdown.Count,
			})
		}
	}

	if countLarge > 0 {
		combined = append(combined, PackBreakdown{
			Label: largest.Label,
			Size:  largest.Size,
			Count: countLarge,
		})
	}

	merged := consolidateBreakdowns(combined)

	surplus := uint64(0)
	if totalShipped > quantity {
		surplus = totalShipped - quantity
	}

	return &CalculationResult{
		RequestedItems: quantity,
		ShippedItems:   totalShipped,
		Surplus:        surplus,
		TotalPacks:     totalPacks,
		Combination:    merged,
	}
}

// consolidateBreakdowns merges entries with the same label/size to keep the
// final combination tidy.
func consolidateBreakdowns(items []PackBreakdown) []PackBreakdown {
	if len(items) == 0 {
		return nil
	}
	type key struct {
		label string
		size  int
	}
	counts := make(map[key]uint64, len(items))
	for _, item := range items {
		if item.Count == 0 {
			continue
		}
		k := key{label: item.Label, size: item.Size}
		counts[k] += item.Count
	}
	result := make([]PackBreakdown, 0, len(counts))
	for k, count := range counts {
		result = append(result, PackBreakdown{
			Label: k.label,
			Size:  k.size,
			Count: count,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Size == result[j].Size {
			return result[i].Label < result[j].Label
		}
		return result[i].Size > result[j].Size
	})
	return result
}

// evaluateHeuristicAttempt is run by each worker: it clamps how many of the
// largest pack we try, solves the remainder, and then merges both parts.
func evaluateHeuristicAttempt(quantity uint64, packs []models.PackSize, largest models.PackSize, countLarge uint64) (*CalculationResult, error) {
	largestSize := uint64(largest.Size)
	totalLarge, overflow := mulUint64(countLarge, largestSize)
	var remainder uint64
	if overflow || totalLarge >= quantity {
		remainder = 0
	} else {
		remainder = quantity - totalLarge
	}

	var remainderResult *CalculationResult
	var err error
	if remainder == 0 {
		remainderResult = &CalculationResult{
			RequestedItems: 0,
			ShippedItems:   0,
			Surplus:        0,
			TotalPacks:     0,
			Combination:    nil,
		}
	} else {
		remainderResult, err = exactSolveDP(remainder, packs)
		if err != nil {
			return nil, err
		}
	}

	return mergeCombination(quantity, remainderResult, largest, countLarge), nil
}

// mulUint64 multiplies two uint64 values while reporting overflow.
func mulUint64(a, b uint64) (uint64, bool) {
	if a == 0 || b == 0 {
		return 0, false
	}
	if a > MaxQuantity/b {
		return 0, true
	}
	return a * b, false
}

// addUint64 adds two uint64 values while reporting overflow.
func addUint64(a, b uint64) (uint64, bool) {
	sum := a + b
	if sum < a {
		return 0, true
	}
	return sum, false
}
