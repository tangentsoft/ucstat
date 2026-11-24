BIN    := ucstat
UTIL   := clean generate lint
DIST   := container cntlocal install login release
TABLES := internal/age/tables.go

TASK := $(shell { command -v task 2>/dev/null || command -v go-task 2>/dev/null || true; })
GO_SOURCES := $(shell find cmd internal/age internal/scan internal/version \
	-name '*.go' ! -path 'internal/age/gen/*' 2>/dev/null | sort)

build: $(BIN)

test:
	@$(TASK) BRANCH=trunk test

$(BIN): go.mod go.sum Taskfile.yaml $(TABLES) $(GO_SOURCES)
	@$(TASK) --force ucstat

$(TABLES):
	@$(TASK) generate

$(UTIL) $(DIST):
	@$(TASK) $@
