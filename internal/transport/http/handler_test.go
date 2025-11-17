package http

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"shipsnpacks/internal/repositories"
	"shipsnpacks/internal/services"
)

type renderedResponse struct {
	Template string       `json:"template"`
	Data     HomePageData `json:"data"`
}

type captureViews struct{}

func (captureViews) Load() error { return nil }

func (captureViews) Render(w io.Writer, name string, data interface{}, _ ...string) error {
	payload := renderedResponse{Template: name}
	switch v := data.(type) {
	case HomePageData:
		payload.Data = v
	case *HomePageData:
		payload.Data = *v
	}
	return json.NewEncoder(w).Encode(payload)
}

func setupTestApp(t *testing.T) (*fiber.App, *repositories.PackSizeRepository) {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite memory database: %v", err)
	}

	if err := repositories.AutoMigrate(db); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}

	repo := repositories.NewPackSizeRepository(db)
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		Views:                 &captureViews{},
	})

	handler := NewHandler(repo, services.NewCalculator())
	RegisterRoutes(app, handler)

	return app, repo
}

func performRequest(t *testing.T, app *fiber.App, req *http.Request) *http.Response {
	t.Helper()

	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("perform request %s %s: %v", req.Method, req.URL.Path, err)
	}

	return resp
}

func decodeHomeResponse(t *testing.T, resp *http.Response) renderedResponse {
	t.Helper()
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	var payload renderedResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal response: %v\nbody: %s", err, string(body))
	}

	return payload
}

func decodeJSON[T any](t *testing.T, resp *http.Response, target *T) {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if err := json.Unmarshal(body, target); err != nil {
		t.Fatalf("decode json: %v\nbody: %s", err, string(body))
	}
}

func TestHomeListsExistingPackSizes(t *testing.T) {
	app, repo := setupTestApp(t)

	if _, err := repo.Create(context.Background(), "Demo Pack", 25); err != nil {
		t.Fatalf("seed pack: %v", err)
	}

	resp := performRequest(t, app, httptest.NewRequest(http.MethodGet, "/", nil))
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	result := decodeHomeResponse(t, resp)
	if result.Template != "home" {
		t.Fatalf("expected template home, got %s", result.Template)
	}

	if len(result.Data.PackSizes) != 1 || result.Data.PackSizes[0].Label != "Demo Pack" {
		t.Fatalf("expected pack list with Demo Pack, got %+v", result.Data.PackSizes)
	}
}

func TestAPICreatePackSizeSuccess(t *testing.T) {
	app, repo := setupTestApp(t)

	body := `{"label":"XL Pack","size":120}`
	req := httptest.NewRequest(http.MethodPost, "/api/packs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp := performRequest(t, app, req)
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode)
	}
	var payload packResponse
	decodeJSON(t, resp, &payload)
	if payload.Pack == nil || payload.Pack.Label != "XL Pack" {
		t.Fatalf("unexpected payload: %+v", payload)
	}

	packs, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("list packs: %v", err)
	}
	if len(packs) != 1 || packs[0].Label != "XL Pack" {
		t.Fatalf("unexpected packs after create: %+v", packs)
	}
}

func TestAPICreatePackValidationErrors(t *testing.T) {
	app, _ := setupTestApp(t)

	req := httptest.NewRequest(http.MethodPost, "/api/packs", strings.NewReader(`{"label":"","size":0}`))
	req.Header.Set("Content-Type", "application/json")

	resp := performRequest(t, app, req)
	if resp.StatusCode != fiber.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", resp.StatusCode)
	}
	var payload apiError
	decodeJSON(t, resp, &payload)
	if payload.Errors["label"] == "" || payload.Errors["size"] == "" {
		t.Fatalf("expected validation errors, got %+v", payload)
	}
}

func TestAPIDeletePackSizeRemovesRecord(t *testing.T) {
	app, repo := setupTestApp(t)

	pack, err := repo.Create(context.Background(), "Temp Pack", 15)
	if err != nil {
		t.Fatalf("seed pack: %v", err)
	}

	deleteURL := fmt.Sprintf("/api/packs/%d", pack.ID)
	req := httptest.NewRequest(http.MethodDelete, deleteURL, nil)

	resp := performRequest(t, app, req)
	if resp.StatusCode != fiber.StatusNoContent {
		t.Fatalf("expected status 204, got %d", resp.StatusCode)
	}

	remaining, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("list packs: %v", err)
	}
	if len(remaining) != 0 {
		t.Fatalf("expected pack to be deleted, but found %+v", remaining)
	}
}

func TestAPICalculateReturnsCombination(t *testing.T) {
	app, repo := setupTestApp(t)

	seeds := []struct {
		label string
		size  int
	}{
		{"Small", 20},
		{"Medium", 40},
		{"Large", 60},
	}

	for _, seed := range seeds {
		if _, err := repo.Create(context.Background(), seed.label, seed.size); err != nil {
			t.Fatalf("seed pack %s: %v", seed.label, err)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(`{"items":"100"}`))
	req.Header.Set("Content-Type", "application/json")

	resp := performRequest(t, app, req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	var payload calculationResponse
	decodeJSON(t, resp, &payload)
	if payload.Result == nil {
		t.Fatal("expected calculation result, got nil")
	}

	if payload.Result.ShippedItems != uint64(100) || payload.Result.TotalPacks != uint64(2) {
		t.Fatalf("unexpected calculation summary: %+v", payload.Result)
	}
}

func TestAPICalculateReportsValidationError(t *testing.T) {
	app, _ := setupTestApp(t)

	req := httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(`{"items":"0"}`))
	req.Header.Set("Content-Type", "application/json")

	resp := performRequest(t, app, req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode)
	}

	var payload apiError
	decodeJSON(t, resp, &payload)
	if payload.Error == "" {
		t.Fatal("expected calculation error message")
	}
}
