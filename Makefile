# matthewaburton: Matt Burton's GitHub profile, drawn from mattburton.dev's source.
# Run 'make' to list the commands, and make setup once, to install the pinned tools
# into bin/.
#
# Every go command here runs on the Go that go.mod names, so the figure is drawn by the
# same Go everywhere. Go fetches that toolchain if it isn't installed.

GO_VERSION := 1.26.11
export GOTOOLCHAIN := go$(GO_VERSION)

GOLANGCI_LINT_VERSION ?= v2.11.3

BIN := bin
GOLANGCI := $(BIN)/golangci-lint

SITE_SLUG := matthewaburton/matthewaburton.github.io
SITE_REPO := https://github.com/$(SITE_SLUG)
SITE_DIR  := build/site

.DEFAULT_GOAL := help

.PHONY: help setup latest site profile fonts check test vet lint fmt\:check fused\:check profile\:check

help: ## List the commands
	@grep -E '^([a-zA-Z_-]|\\:)+:.*## ' $(MAKEFILE_LIST) | sed -E 's/^(([a-zA-Z_-]|\\:)+):[^#]*## /\1\t/; s/\\:/:/g' | expand -t 16

setup: ## Install golangci-lint into bin/, built with the Go that go.mod names
	GOBIN=$(abspath $(BIN)) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

latest: ## Set SITE to the site's latest release, as GitHub has it (needs gh); a tag alone is not a release
	@tag="$$(gh api repos/$(SITE_SLUG)/releases/latest --jq .tag_name)" && test -n "$$tag" || { echo "latest: the site has no release"; exit 1; }; \
	echo "$$tag" > SITE && echo "SITE is $$tag"

site: ## Check out the release SITE names into build/site
	rm -rf $(SITE_DIR)
	git -c advice.detachedHead=false clone -q --depth 1 --branch "$$(cat SITE)" $(SITE_REPO) $(SITE_DIR)

profile: ## Draw the figure, and write the README's sections, from build/site
	go run ./cmd/profile -site $(SITE_DIR)

fonts: ## Cut the face in internal/letters/fonts from its pinned upstream file (needs uv)
	scripts/fonts.sh

check: fmt\:check vet lint test fused\:check profile\:check ## Run every check, as CI does (needs make site)

test: ## Run the tests
	go test ./...

vet: ## Run go vet
	go vet ./...

lint: ## Lint with .golangci.yml
	@test -x $(GOLANGCI) || (echo "Run 'make setup' to install golangci-lint" && exit 1)
	$(GOLANGCI) run ./...

fmt\:check: ## Fail if any Go file isn't formatted
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "run gofmt -w ."; exit 1; }

fused\:check: ## Fail if Go fuses a multiply and an add anywhere in the module, built for arm64 or amd64 v3
	scripts/check-fused.sh

profile\:check: ## Fail if the README's sections or the images differ from what build/site draws
	go run ./cmd/profile -site $(SITE_DIR) -check
