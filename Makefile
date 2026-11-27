# minecraft — local Paper server + mineflayer AI co-op player (CLI + MCP server)
#
#   make            build the Go binary, then run vet + tests + line check
#   make build      Go binary only → bin/minecraft-tool
#   make test       go test ./...
#   make vet        go vet ./...
#   make fmt-check  gofmt check
#   make check      fmt-check + vet + test + check-lines
#   make server     start the local Paper server (127.0.0.1:25565)
#   make bot        start the mineflayer bot daemon
#   make mcp        run the MCP server on stdio
#   make doctor     check java/node/paper/server/bot/opencode

GO       ?= go
ROOT     := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
BIN      := $(ROOT)/bin
GODIR    := $(ROOT)/go
LINECAP  := 800

.PHONY: all build test vet fmt fmt-check check-lines check server bot mcp doctor clean

all: build check

build:
	cd $(GODIR) && $(GO) build -o $(BIN)/minecraft-tool ./cmd/minecraft-tool

test:
	cd $(GODIR) && $(GO) test ./...

vet:
	cd $(GODIR) && $(GO) vet ./...

fmt:
	cd $(GODIR) && gofmt -w ./cmd ./internal

fmt-check:
	@out=$$(cd $(GODIR) && gofmt -l ./cmd ./internal); \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

check-lines:
	@bad=0; \
	for f in $$(find $(GODIR)/cmd $(GODIR)/internal -name '*.go'); do \
		n=$$(wc -l < "$$f" | tr -d ' '); \
		if [ "$$n" -gt $(LINECAP) ]; then echo "$$f: $$n lines (> $(LINECAP))"; bad=1; fi; \
	done; \
	exit $$bad

check: fmt-check vet test check-lines
	@echo "minecraft: all checks passed"

server: build
	$(BIN)/minecraft-tool server start

bot: build
	$(BIN)/minecraft-tool bot start

mcp: build
	$(BIN)/minecraft-tool mcp

doctor: build
	$(BIN)/minecraft-tool doctor

clean:
	rm -f $(BIN)/minecraft-tool
