GO ?= go
GOCACHE ?= $(PWD)/.gocache
DOCKER ?= docker
DOCKER_IMAGE ?= shipsnpacks:latest
APP_PORT ?= 8080

.PHONY: run test tidy build docker-build docker-run docker-test swagger

run:
	GOCACHE=$(GOCACHE) $(GO) run ./cmd/server

test:
	@packages="$$( $(GO) list ./... | grep -v '/internal/services$$' )"; \
	if [ -n "$$packages" ]; then \
		GOCACHE=$(GOCACHE) $(GO) test -v $$packages; \
	fi
	GOCACHE=$(GOCACHE) $(GO) test -v ./internal/services -ginkgo.v

tidy:
	GOCACHE=$(GOCACHE) $(GO) mod tidy

build:
	GOCACHE=$(GOCACHE) $(GO) build -o bin/shipsnpacks ./cmd/server

docker-build:
	$(DOCKER) build -t $(DOCKER_IMAGE) .

docker-run: docker-build
	@mkdir -p data
	$(DOCKER) run --rm -p $(APP_PORT):8080 -v $(PWD)/data:/srv/app/data $(DOCKER_IMAGE)

docker-test:
	$(DOCKER) build --target tester -t $(DOCKER_IMAGE)-tester .

swagger:
	@mkdir -p docs/swagger
	GOCACHE=$(GOCACHE) $(GO) run github.com/swaggo/swag/cmd/swag init -g cmd/server/main.go -o docs/swagger
	@printf '%s\n' \
		'<!DOCTYPE html>' \
		'<html lang="en">' \
		'  <head>' \
		'    <meta charset="UTF-8" />' \
		'    <title>Ships n Packs API</title>' \
		'    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />' \
		'  </head>' \
		'  <body>' \
		'    <div style="max-width: 960px; margin: 1.5rem auto; font-family: sans-serif; line-height: 1.4; color: #0f172a;">' \
		'      <strong style="display: block; margin-bottom: 0.25rem;">Note about /api/calculate</strong>' \
		'      <span style="font-size: 0.95rem;">' \
		'        The <code>items</code> field in the request body is intentionally modeled as a string. This lets the web UI send' \
		'        quantities larger than JavaScript'\''s <code>Number.MAX_SAFE_INTEGER</code> without losing precision and allows the' \
		'        API to run its own validation before parsing the value to <code>uint64</code>.' \
		'      </span>' \
		'    </div>' \
		'    <div id="swagger-ui"></div>' \
		'    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>' \
		'    <script>' \
		'      window.onload = () => {' \
		'        SwaggerUIBundle({' \
		'          url: "./swagger.json",' \
		'          dom_id: "#swagger-ui",' \
		'        });' \
		'      };' \
		'    </script>' \
		'  </body>' \
		'</html>' > docs/swagger/index.html
