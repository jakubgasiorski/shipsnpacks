package services

import (
	"sync"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"shipsnpacks/internal/models"
)

func TestCalculator(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Calculator Suite")
}

var _ = Describe("Calculator", func() {
	var (
		calc  Calculator
		packs []models.PackSize
	)

	BeforeEach(func() {
		calc = NewCalculator()
		packs = []models.PackSize{
			{ID: 1, Label: "Small", Size: 20},
			{ID: 2, Label: "Medium", Size: 40},
			{ID: 3, Label: "Large", Size: 60},
		}
	})

	Describe("input validation", func() {
		It("rejects zero quantity", func() {
			_, err := calc.Solve(0, packs)
			Expect(err).To(MatchError(ErrInvalidQuantity))
		})

		It("rejects empty pack list", func() {
			_, err := calc.Solve(10, []models.PackSize{})
			Expect(err).To(MatchError(ErrNoPackSizes))
		})
	})

	Describe("exact solver combinations", func() {
		var matrixPacks []models.PackSize

		BeforeEach(func() {
			matrixPacks = []models.PackSize{
				{ID: 1, Label: "P3", Size: 3},
				{ID: 2, Label: "P5", Size: 5},
				{ID: 3, Label: "P8", Size: 8},
				{ID: 4, Label: "P10", Size: 10},
				{ID: 5, Label: "P12", Size: 12},
				{ID: 6, Label: "P15", Size: 15},
				{ID: 7, Label: "P20", Size: 20},
				{ID: 8, Label: "P25", Size: 25},
				{ID: 9, Label: "P30", Size: 30},
				{ID: 10, Label: "P40", Size: 40},
			}
		})

		DescribeTable("solves diverse pack combinations without surplus",
			func(quantity, shipped, total uint64) {
				result, err := calc.Solve(quantity, matrixPacks)
				Expect(err).NotTo(HaveOccurred())
				Expect(result.RequestedItems).To(Equal(quantity))
				Expect(result.ShippedItems).To(Equal(shipped))
				Expect(result.TotalPacks).To(Equal(total))
				Expect(result.Surplus).To(BeZero())
			},
			Entry("exact smallest pack", uint64(3), uint64(3), uint64(1)),
			Entry("small blend", uint64(14), uint64(14), uint64(3)),
			Entry("single medium pack", uint64(25), uint64(25), uint64(1)),
			Entry("tri pack exact", uint64(26), uint64(26), uint64(3)),
			Entry("balanced threes", uint64(39), uint64(39), uint64(3)),
			Entry("avoid large overage", uint64(41), uint64(41), uint64(3)),
			Entry("dozen usage", uint64(57), uint64(57), uint64(3)),
			Entry("multi pack mix", uint64(63), uint64(63), uint64(3)),
			Entry("high value mix", uint64(78), uint64(78), uint64(3)),
			Entry("complex five pack", uint64(99), uint64(99), uint64(5)),
		)
	})

	Context("overage handling", func() {
		It("returns the smallest acceptable overage", func() {
			result, err := calc.Solve(51, packs)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.ShippedItems).To(Equal(uint64(60)))
			Expect(result.Surplus).To(Equal(uint64(9)))
			Expect(result.TotalPacks).To(Equal(uint64(1)))
		})
	})

	Context("sparse pack coverage", func() {
		It("chooses the minimal overage when exact match is impossible", func() {
			incompatible := []models.PackSize{
				{ID: 1, Label: "Even", Size: 50},
				{ID: 2, Label: "Block", Size: 75},
				{ID: 3, Label: "Huge", Size: 200},
			}
			result, err := calc.Solve(113, incompatible)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.ShippedItems).To(Equal(uint64(125)))
			Expect(result.Surplus).To(Equal(uint64(12)))
			Expect(result.TotalPacks).To(Equal(uint64(2)))
		})
	})

	Context("heuristic solver", func() {
		var heavyPacks []models.PackSize

		BeforeEach(func() {
			heavyPacks = []models.PackSize{
				{ID: 1, Label: "Mini", Size: 50},
				{ID: 2, Label: "Regular", Size: 120},
				{ID: 3, Label: "Mega", Size: 240},
				{ID: 4, Label: "Ultra", Size: 320},
			}
		})

		It("matches exact quantity for large orders", func() {
			quantity := exactSolveThreshold + 720
			result, err := calc.Solve(quantity, heavyPacks)
			Expect(err).NotTo(HaveOccurred())
			Expect(result.RequestedItems).To(Equal(quantity))
			Expect(result.ShippedItems).To(Equal(quantity))
			Expect(result.TotalPacks).To(BeNumerically(">", 0))
		})
	})

	Context("concurrent usage", func() {
		It("handles many simultaneous Solve calls without data races", func() {
			var wg sync.WaitGroup
			quantities := []uint64{
				25, 40, 63, 77, 91, 118, 135, 150, 181, 199,
				206, 240, 265, 300, 350, 380, 401, 420, 440, 480,
			}
			for _, quantity := range quantities {
				q := quantity
				wg.Add(1)
				go func() {
					defer GinkgoRecover()
					defer wg.Done()
					result, err := calc.Solve(q, packs)
					Expect(err).NotTo(HaveOccurred())
					Expect(result.RequestedItems).To(Equal(q))
					Expect(result.ShippedItems).To(BeNumerically(">=", q))
				}()
			}
			wg.Wait()
		})
	})
})
