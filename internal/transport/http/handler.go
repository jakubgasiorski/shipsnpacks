package http

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"shipsnpacks/internal/models"
	"shipsnpacks/internal/repositories"
	"shipsnpacks/internal/services"
)

type Handler struct {
	repo       *repositories.PackSizeRepository
	calculator services.Calculator
}

type HomePageData struct {
	PackSizes []models.PackSize
}

type packRequest struct {
	Label string `json:"label"`
	Size  int    `json:"size"`
}

type packResponse struct {
	Pack *models.PackSize `json:"pack"`
}

type packsResponse struct {
	Packs []models.PackSize `json:"packs"`
}

type calculationRequest struct {
	// Items stays a string so the UI can send very large values without losing precision
	// in JavaScript and so the API can run its own validation before parsing.
	Items string `json:"items"`
}

type calculationResponse struct {
	Input    string                      `json:"input"`
	Quantity uint64                      `json:"quantity"`
	Result   *services.CalculationResult `json:"result,omitempty"`
	Duration string                      `json:"duration,omitempty"`
	Memory   string                      `json:"memory,omitempty"`
	Error    string                      `json:"error,omitempty"`
}

type apiError struct {
	Error  string            `json:"error"`
	Errors map[string]string `json:"errors,omitempty"`
}

func NewHandler(repo *repositories.PackSizeRepository, calculator services.Calculator) *Handler {
	return &Handler{
		repo:       repo,
		calculator: calculator,
	}
}

func RegisterRoutes(app *fiber.App, handler *Handler) {
	app.Get("/", handler.Home)

	api := app.Group("/api")
	api.Get("/packs", handler.APIListPacks)
	api.Post("/packs", handler.APICreatePack)
	api.Delete("/packs/:id", handler.APIDeletePack)
	api.Post("/calculate", handler.APICalculate)
}

// Home godoc
// @Summary Display the main UI with pack sizes and calculator.
// @Tags UI
// @Produce text/html
// @Success 200 {string} string
// @Router / [get]
func (h *Handler) Home(c *fiber.Ctx) error {
	data, err := h.defaultData(c)
	if err != nil {
		return err
	}
	return c.Render("home", data)
}

// APIListPacks godoc
// @Summary List configured pack sizes.
// @Tags Packs
// @Produce json
// @Success 200 {object} packsResponse
// @Router /api/packs [get]
func (h *Handler) APIListPacks(c *fiber.Ctx) error {
	packs, err := h.repo.List(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apiError{Error: "failed to list pack sizes"})
	}
	return c.JSON(packsResponse{Packs: packs})
}

// APICreatePack godoc
// @Summary Create a new pack size.
// @Tags Packs
// @Accept json
// @Produce json
// @Param pack body packRequest true "Pack payload"
// @Success 201 {object} packResponse
// @Failure 422 {object} apiError
// @Router /api/packs [post]
func (h *Handler) APICreatePack(c *fiber.Ctx) error {
	var req packRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apiError{Error: "invalid JSON payload"})
	}

	req.Label = strings.TrimSpace(req.Label)
	errors := validatePackInput(req.Label, req.Size)
	if len(errors) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(apiError{
			Error:  "validation failed",
			Errors: errors,
		})
	}

	pack, err := h.repo.Create(c.Context(), req.Label, req.Size)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apiError{Error: "failed to create pack"})
	}

	return c.Status(fiber.StatusCreated).JSON(packResponse{Pack: pack})
}

// APIDeletePack godoc
// @Summary Delete a pack size.
// @Tags Packs
// @Produce json
// @Param id path int true "Pack ID"
// @Success 204 {string} string
// @Router /api/packs/{id} [delete]
func (h *Handler) APIDeletePack(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apiError{Error: "invalid pack id"})
	}

	if err := h.repo.Delete(c.Context(), uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apiError{Error: "failed to delete pack"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// APICalculate godoc
// @Summary Run the calculator and return JSON.
// @Tags Calculator
// @Accept json
// @Produce json
// @Param payload body calculationRequest true "Calculation payload"
// @Success 200 {object} calculationResponse
// @Failure 400 {object} apiError
// @Router /api/calculate [post]
func (h *Handler) APICalculate(c *fiber.Ctx) error {
	var req calculationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apiError{Error: "invalid JSON payload"})
	}

	input := strings.TrimSpace(req.Items)
	if input == "" {
		return c.Status(fiber.StatusBadRequest).JSON(apiError{Error: "items value is required"})
	}

	packs, err := h.repo.List(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apiError{Error: "failed to load pack sizes"})
	}

	maxAllowed := maxAllowedQuantity(packs)
	quantity, convErr := strconv.ParseUint(input, 10, 64)
	if convErr != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apiError{Error: parseQuantityError(convErr, maxAllowed)})
	}

	if quantity == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(apiError{Error: "Please provide a positive number of items."})
	}

	if maxAllowed > 0 && quantity > maxAllowed {
		return c.Status(fiber.StatusBadRequest).JSON(apiError{Error: maxQuantityError(maxAllowed)})
	}

	result, duration, memory, calcErr := h.runCalculation(quantity, packs)
	if calcErr != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apiError{Error: calculationErrorMessage(calcErr)})
	}

	return c.JSON(calculationResponse{
		Input:    input,
		Quantity: quantity,
		Result:   result,
		Duration: duration.String(),
		Memory:   memory,
	})
}

func (h *Handler) defaultData(c *fiber.Ctx) (*HomePageData, error) {
	packs, err := h.repo.List(c.Context())
	if err != nil {
		return nil, err
	}

	return &HomePageData{
		PackSizes: packs,
	}, nil
}

func (h *Handler) runCalculation(quantity uint64, packs []models.PackSize) (*services.CalculationResult, time.Duration, string, error) {
	start := time.Now()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	result, calcErr := h.calculator.Solve(quantity, packs)
	duration := time.Since(start)
	runtime.ReadMemStats(&after)
	if calcErr != nil {
		return nil, 0, "", calcErr
	}
	return result, duration, formatBytes(memoryDiff(before.TotalAlloc, after.TotalAlloc)), nil
}

func maxAllowedQuantity(packs []models.PackSize) uint64 {
	if len(packs) == 0 {
		return services.MaxQuantity
	}
	maxSize := 0
	for _, pack := range packs {
		if pack.Size > maxSize {
			maxSize = pack.Size
		}
	}
	if maxSize <= 0 {
		return services.MaxQuantity
	}
	size := uint64(maxSize)
	if size >= services.MaxQuantity {
		return services.MaxQuantity
	}
	return services.MaxQuantity - size
}

func maxQuantityError(limit uint64) string {
	return fmt.Sprintf("Items value must be less than or equal to %s.", strconv.FormatUint(limit, 10))
}

func parseQuantityError(err error, limit uint64) string {
	if numErr, ok := err.(*strconv.NumError); ok && numErr.Err == strconv.ErrRange {
		return maxQuantityError(limit)
	}
	return "Please provide a positive number of items."
}

func memoryDiff(before, after uint64) uint64 {
	if after >= before {
		return after - before
	}
	return 0
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := unit, 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	value := float64(bytes) / float64(div)
	return fmt.Sprintf("%.2f %cB", value, "KMGTPE"[exp])
}

func validatePackInput(label string, size int) map[string]string {
	errors := map[string]string{}
	if label == "" {
		errors["label"] = "Label is required"
	}
	if size <= 0 {
		errors["size"] = "Pack size must be a positive number"
	}
	if len(errors) == 0 {
		return nil
	}
	return errors
}

func calculationErrorMessage(err error) string {
	switch err {
	case services.ErrNoPackSizes:
		return "Add at least one pack size before running calculations."
	case services.ErrInvalidQuantity:
		return "Items value must be greater than zero."
	case services.ErrNoCombination:
		return "No combination of pack sizes matches the requested amount."
	default:
		return err.Error()
	}
}
