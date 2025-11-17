# Delivery Phases

## Phase 1 – Core calculator (this release)
- Pack size management (add/remove, stored in SQLite).
- Exact-fit algorithm that minimizes the number of packs.
- Fiber + Flowbite UI with automatic dark mode and responsive layout.
- Run instructions plus baseline unit tests for the calculator engine.

## Phase 2 – Operational tooling
- Persist order history and allow instant recalculations.
- CSV import/export for pack configurations and computed results.
- Change audit trail and the ability to star favorite combinations.
- Capture calculation telemetry (duration, algorithm path, pack distribution) and surface optimization toggles so we can compare DP vs heuristic strategies on production-sized orders.

## Phase 3 – Automation & insights
- Public REST API for other systems.
