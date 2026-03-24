GO ?= go
ROOT := $(CURDIR)
GOWORK_FILE := $(ROOT)/go.work
GOCACHE_DIR := $(ROOT)/.cache/go-build
GOMODCACHE_DIR := $(ROOT)/.cache/go-mod
GOENV := GO111MODULE=on GOWORK=$(GOWORK_FILE) GOCACHE=$(GOCACHE_DIR) GOMODCACHE=$(GOMODCACHE_DIR) GOPROXY=off
MODULE_DIRS := \
	shared/kit \
	lessons/01-basics \
	lessons/02-packages \
	lessons/03-errors-testing \
	lessons/04-concurrency \
	lessons/05-io-json \
	lessons/06-http \
	lessons/07-storage \
	lessons/08-tooling \
	projects/task-api

.PHONY: fmt test run-task-api run-basics

fmt:
	@find . -name '*.go' -type f -print0 | xargs -0 $(GO) fmt

test:
	@mkdir -p $(GOCACHE_DIR) $(GOMODCACHE_DIR)
	@for dir in $(MODULE_DIRS); do \
		echo "==> testing $$dir"; \
		(cd $$dir && $(GOENV) $(GO) test ./...); \
	done

run-task-api:
	@mkdir -p $(GOCACHE_DIR) $(GOMODCACHE_DIR)
	@$(GOENV) $(GO) run ./projects/task-api/cmd/server

run-basics:
	@mkdir -p $(GOCACHE_DIR) $(GOMODCACHE_DIR)
	@$(GOENV) $(GO) run ./lessons/01-basics
