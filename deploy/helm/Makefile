CHART := repo-settings

.PHONY: ci lint template unittest helm-docs helm-docs-check

# Every chart check that needs no cluster.
ci: lint template unittest helm-docs-check

lint:
	helm lint $(CHART) --strict
	@set -e; for f in $(CHART)/ci/*.yaml; do echo "== lint $$f"; helm lint $(CHART) --strict -f "$$f"; done

# The chart refuses to render without credentials, so there is no bare render.
template:
	@set -e; for f in $(CHART)/ci/*.yaml; do echo "== render $$f"; helm template repo-settings ./$(CHART) -f "$$f" > /dev/null; done

unittest:
	helm unittest $(CHART)

# Pinned to the version whose output is committed.
helm-docs:
	go run github.com/norwoodj/helm-docs/cmd/helm-docs@v1.14.2 --chart-search-root=.

helm-docs-check: helm-docs
	@git diff --exit-code -- $(CHART)/README.md || (echo "README.md is out of date: run 'make -C deploy/helm helm-docs' and commit it" && exit 1)
