TASK := $(shell { command -v task 2>/dev/null || command -v go-task 2>/dev/null || true; })

BIN  := ucstat
UTIL := clean generate lint
DIST := container cntlocal install login release

TABLES := internal/age/tables.go

# Go packages that make up the binary (exclude the age generator tool).
GO_SOURCES := $(shell find cmd internal/age internal/scan internal/version \
	-name '*.go' ! -path 'internal/age/gen/*' 2>/dev/null | sort)

.PHONY: build test $(UTIL) $(DIST)
.DEFAULT_GOAL := build

build: $(BIN)

# Generated Age tables: not committed; create once, keep across clean.
$(TABLES):
	$(TASK) generate

# Rebuild only when inputs change (repeated `make` is a no-op).
# --force: Make already decided the binary is stale; Task's default
# checksum method would otherwise skip a pure mtime bump.
$(BIN): go.mod go.sum Taskfile.yaml $(TABLES) $(GO_SOURCES)
	$(TASK) --force ucstat

test:
	$(TASK) BRANCH=trunk test

$(UTIL) $(DIST):
	$(TASK) $@
