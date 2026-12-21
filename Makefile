# Atalhos de desenvolvimento: make (ou make help) lista os comandos.

# config de desenvolvimento, para não mexer na real
DEV := .dev
# gravação do GIF do README: binário, config e dados descartáveis
DEMO := $(DEV)/demo

.DEFAULT_GOAL := help
.PHONY: help dev test lint sounds gif

help: ## lista os comandos
	@grep -E '^[a-z-]+:.*## ' Makefile | awk -F':.*## ' '{printf "  %-6s %s\n", $$1, $$2}'

dev: ## abre o menu sem instalar; ARGS=pomodoro abre a ferramenta direto
	@mkdir -p $(DEV)
	@for f in conf/*.yaml.example; do \
		d=$(DEV)/$$(basename $$f .example); test -f $$d || cp $$f $$d; \
	done
	TOOLS_CLI_CONF=$(DEV) TOOLS_CLI_SOUNDS=sounds XDG_DATA_HOME=$(CURDIR)/$(DEV)/data go run ./cmd/tools $(ARGS)

test: ## testes com -race
	go test -race ./...

lint: ## go vet e golangci-lint
	go vet ./...
	golangci-lint run

sounds: ## regera os .wav de sounds/ (scripts/sounds)
	go run ./scripts/sounds sounds

gif: ## regrava o GIF e os prints do README (precisa de vhs e python3)
	@command -v vhs >/dev/null || { echo "falta o vhs: brew install vhs" >&2; exit 1; }
	@rm -rf $(DEMO) && mkdir -p $(DEMO)/bin $(DEMO)/conf docs/assets
	go build -o $(DEMO)/bin/tools ./cmd/tools
	@python3 scripts/demo/history.py $(DEMO)/data
	PATH="$(CURDIR)/$(DEMO)/bin:$$PATH" TOOLS_CLI_CONF="$(CURDIR)/$(DEMO)/conf" \
		XDG_DATA_HOME="$(CURDIR)/$(DEMO)/data" TOOLS_CLI_SOUNDS="$(CURDIR)/sounds" \
		vhs scripts/demo/pomodoro.tape
