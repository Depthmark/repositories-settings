.PHONY: build test test-race coverage lint vet fmt fmt-check vuln-check docker docker-load ci clean \
        schemas schemas-check \
        docs-serve docs-build docs-check docs-links docs-style docs-fields docs-translations docs-hugo-version \
        docs-satellites

# ─── Build ───────────────────────────────────────────────────────────────────

build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/repo-settings ./cmd/repo-settings

# ─── Test ────────────────────────────────────────────────────────────────────

test:
	go test ./...

test-race:
	go test -race ./...

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out
	@echo "---"
	@echo "HTML report: go tool cover -html=coverage.out -o coverage.html"

# ─── Lint & Vet ──────────────────────────────────────────────────────────────

lint:
	golangci-lint run ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "ERROR: files not formatted:" && gofmt -l . && exit 1)

# ─── Security ────────────────────────────────────────────────────────────────

vuln-check:
	govulncheck ./...

# ─── Docker ──────────────────────────────────────────────────────────────────

docker:
	docker build -t repo-settings:local .

docker-load:
	docker build -t repo-settings:local --load .

# ─── CI (local) ──────────────────────────────────────────────────────────────

ci: vet fmt-check lint test-race build

# ─── Schemas ─────────────────────────────────────────────────────────────────

# Write docs/static/schemas/v1/ from the check tags of internal/config (ADR 0006)
schemas:
	go generate ./internal/config/...

# check-jsonschema's verdict on the corpus of internal/config/testdata/settings;
# `go test ./internal/config/` gives the engine's. CHECK_JSONSCHEMA names the
# binary, pinned in .github/workflows/schemas.yml.
schemas-check:
	python3 .github/scripts/check-schemas.py

# ─── Documentation ───────────────────────────────────────────────────────────

HUGO ?= hugo
HUGO_SOURCE ?= docs
# Pinned in docs/.hugo-version and read by the docs workflows, so a local build
# warns when it runs another version than CI.
HUGO_VERSION := $(shell cat docs/.hugo-version 2>/dev/null)
DOCS_BASE_URL ?= https://depthmark.github.io/repositories-settings/

# The Helm chart's pages are imported from Depthmark/repositories-settings-helm
# as a Hugo module, pinned in docs/go.mod, and mounted under
# /integrations/helm-chart/. To build against a local checkout of the chart,
# before its change merges or to test unmerged edits, point HELM_DOCS at that
# repository's ROOT, not its docs/ directory:
#
#   make docs-check HELM_DOCS=../repositories-settings-helm
#
# Never commit a branch import to docs/go.mod; see docs/documentation-contract.md.
HELM_DOCS ?=
HELM_MODULE := github.com/Depthmark/repositories-settings-helm

ifneq ($(strip $(HELM_DOCS)),)
HUGO_REPLACE := HUGO_MODULE_REPLACEMENTS="$(HELM_MODULE) -> $(abspath $(HELM_DOCS))"
else
HUGO_REPLACE :=
endif

# Hugo resolves the chart module through docs/go.mod. Without a pin there and
# without HELM_DOCS, Hugo fails with a raw "go get" error that does not say
# what to do, so say it here. A HELM_DOCS that is not the chart's root would
# mount nothing, silently, so check that too.
docs-satellites:
	@if [ -n "$(HELM_DOCS)" ]; then \
	  if ! grep -q "^module $(HELM_MODULE)$$" "$(HELM_DOCS)/go.mod" 2>/dev/null; then \
	    echo "error: HELM_DOCS=$(HELM_DOCS) is not a checkout of $(HELM_MODULE)."; \
	    echo ""; \
	    echo "  Point it at the repository ROOT, whose go.mod declares the module,"; \
	    echo "  not at its docs/ directory."; \
	    exit 1; \
	  fi; \
	elif ! grep -q "$(HELM_MODULE) " docs/go.mod; then \
	  echo "error: docs/hugo.yaml imports $(HELM_MODULE) but docs/go.mod has no pin for it."; \
	  echo ""; \
	  echo "  Build against a local checkout of the chart:"; \
	  echo ""; \
	  echo "    make $(or $(MAKECMDGOALS),docs-build) HELM_DOCS=../repositories-settings-helm"; \
	  echo ""; \
	  echo "  Or pin a commit of its main branch and commit go.mod and go.sum:"; \
	  echo ""; \
	  echo "    cd docs && hugo mod get $(HELM_MODULE)@<commit>"; \
	  echo ""; \
	  echo "  Never import a branch. See docs/documentation-contract.md."; \
	  exit 1; \
	fi

docs-hugo-version:
	@local="$$($(HUGO) version | sed -n 's/^hugo v\([0-9.]*\).*/\1/p')"; \
	if [ -n "$(HUGO_VERSION)" ] && [ "$$local" != "$(HUGO_VERSION)" ]; then \
	  echo "warning: local Hugo $$local, CI builds with $(HUGO_VERSION) (docs/.hugo-version)"; \
	fi

# Serve the documentation site locally
docs-serve: docs-hugo-version docs-satellites
	$(HUGO_REPLACE) $(HUGO) server --source $(HUGO_SOURCE) --buildDrafts

# Build the documentation site for production
docs-build: docs-hugo-version docs-satellites
	$(HUGO_REPLACE) $(HUGO) --source $(HUGO_SOURCE) --gc --minify --panicOnWarning \
		--baseURL $(DOCS_BASE_URL)

# Every gate the docs-check workflow runs, in the same order. Each one exits
# non-zero on failure: this target is the contract, not a report.
docs-check: docs-build
	python3 docs/scripts/check-translations.py
	python3 docs/scripts/check-links.py --base docs/public --base-path /repositories-settings
	python3 docs/scripts/check-style.py
	python3 docs/scripts/check-fields.py

# Check that every English page has a French counterpart of similar length
docs-translations:
	python3 docs/scripts/check-translations.py

# Validate links and anchors in the generated site
docs-links: docs-build
	python3 docs/scripts/check-links.py --base docs/public --base-path /repositories-settings

# Check the mechanical writing rules listed in docs/README.md
docs-style:
	python3 docs/scripts/check-style.py

# Check that each settings reference table lists the fields of its JSON Schema
docs-fields:
	python3 docs/scripts/check-fields.py

# ─── Act (local GitHub Actions) ──────────────────────────────────────────────

act:
	act pull_request --workflows .github/workflows/ci.yml

act-lint:
	act pull_request --workflows .github/workflows/ci.yml --job lint

act-test:
	act pull_request --workflows .github/workflows/ci.yml --job test

# ─── Clean ───────────────────────────────────────────────────────────────────

clean:
	rm -rf bin/ coverage.out coverage.html
