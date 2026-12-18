# Atalhos de desenvolvimento: make (ou make help) lista os comandos.

# config de desenvolvimento, para não mexer na real
DEV := .dev

.DEFAULT_GOAL := help
.PHONY: help dev test lint sounds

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
