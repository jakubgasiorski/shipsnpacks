# Ships n Packs

A compact Fiber + Gorm + SQLite service that lets operations teams curate pack sizes and calculate the minimum number of packs required for any order. The UI is rendered using Fiber templates, Flowbite/Tailwind styling, and automatically follows the system dark-mode preference. In a real project the interface would likely be implemented with a SPA framework such as Vue.js, but the example keeps everything server-rendered to reduce setup overhead and focus on the calculator.

## Highlights

- Manage pack sizes (create/delete) with persistence in SQLite.
- Whole-pack calculator that ships at least the ordered amount while minimizing extra items and pack count; covered by unit tests in `internal/services`.
- Flowbite-based UI with navigation bar, cards, tables, automatic dark mode, and roadmap section.
- Delivery roadmap documented both on the homepage (`#phases`) and in `docs/phases.md`.

## Calculation algorithms

**Exact dynamic programming.** For requests up to one million items we sort pack sizes, allocate DP tables up to `quantity+maxPack`, and propagate the minimal number of packs to every reachable sum. The solver records both the previous sum and the pack index so we can reconstruct the combination deterministically. It favors lower shipped totals first and fewer packs second, which guarantees the optimal combination for the configured packs. Memory grows with the quantity ceiling, so we keep it on the small/medium inputs where it shines.

**Heuristic parallel solver.** For very large orders we pre-fill the quantity with multiples of the largest pack, fan out 256 attempts across all CPU cores, and run the exact DP only for the remainder of each attempt. The workers keep the best candidate so far and short‑circuit if an exact, zero-surplus solution appears. This keeps throughput reasonable for huge numbers while preserving the same ordering criteria (total shipped, then pack count). It’s deterministic for a given set of packs and attempt count, but relies on good pack coverage to avoid “no combination” results.

## What to monitor in production

- Capture `CalcDuration`, algorithm path (DP vs heuristic), and quantity distribution to spot hot ranges that need tuning.
- Track pack repository changes and sizes because extremely large pack definitions affect the allowable max quantity.
- Record error types (`ErrNoCombination`, validation failures) and concurrent request counts to understand failure modes.
- Collect CPU time and goroutine counts for the calculator so we can adjust worker fan-out or adapt the heuristic attempts safely.

## Requirements

- Go 1.20+ (only when running locally without Docker).
- Docker 24+ (optional, enables container-only workflows).

## Local development

```bash
# Download/update modules (optional)
make tidy

# Start the server on http://localhost:8080
make run
```

### Run with Docker

```bash
# Build runtime image (shipsnpacks:latest by default)
make docker-build

# Start the container; data is persisted in ./data on the host
make docker-run
```

You can change the published port via `APP_PORT=3000 make docker-run`.

## Environment variables

| Variable        | Default       | Description                                  |
|----------------|---------------|----------------------------------------------|
| `PORT`         | `8080`        | HTTP port used by the Fiber server.          |
| `APP_ADDRESS`  | `:<PORT>`     | Full listen address (override when needed).  |
| `DATABASE_PATH`| `data/app.db` | SQLite file path (create automatically).     |

## Tests

```bash
# Native Go toolchain
make test

# Inside Docker (uses the tester stage in Dockerfile)
make docker-test
```

## API documentation

Swagger/OpenAPI docs are generated from inline annotations:

```bash
make swagger
# artifacts land in docs/swagger
```

During local development the server serves the generated docs at http://localhost:8080/swagger/.

## Project phases

High-level roadmap is available in:

- The “Delivery phases” section of the homepage.
- `docs/phases.md` for a textual breakdown of the next milestones.
