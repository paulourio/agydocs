.PHONY: all clean build build-writing build-agent lint test test-writing test-bigquery test-tool-skill-engineering test-gcloud test-conventional-commits test-agent test-kiro-agent install install-gemini install-kiro install-kiro-agent audit help

SHELL := /bin/bash

all: clean build lint test audit

## clean: Remove build artifacts, bytecode, and cache directories
clean:
	@echo "==> Cleaning cache directories and bytecode..."
	@find . -type d -name "__pycache__" -exec rm -rf {} + 2>/dev/null || true
	@find . -type d -name ".ruff_cache" -exec rm -rf {} + 2>/dev/null || true
	@find . -type d -name ".pytest_cache" -exec rm -rf {} + 2>/dev/null || true
	@find . -type d -name ".quality_gate_cache" -exec rm -rf {} + 2>/dev/null || true
	@rm -rf "$${XDG_CACHE_HOME:-$$HOME/.cache}/quality_gate" 2>/dev/null || true
	@find . -type f -name "*.py[cod]" -delete 2>/dev/null || true
	@rm -rf agent/bin/
	@rm -rf writing/bin/
	@echo "Clean completed."

## build: Compile writing quality gate binary and antigravity agent
build: build-writing build-agent

build-writing:
	@echo "==> Compiling writing quality gate binary..."
	@mkdir -p writing/bin
	@cd writing && go build -o bin/quality_gate.tmp ./cmd/quality_gate && mv -f bin/quality_gate.tmp bin/quality_gate
	@echo "Build completed: writing/bin/quality_gate"

build-agent:
	@if [ -d agent ]; then \
		echo "==> Compiling antigravity agent binary..."; \
		mkdir -p agent/bin; \
		cd agent && go build -o bin/antigravity-agent.tmp ./cmd/antigravity-agent && mv -f bin/antigravity-agent.tmp bin/antigravity-agent; \
		echo "Build completed: agent/bin/antigravity-agent"; \
	fi

## lint: Run repository-wide formatting, linting, and static analysis gates
lint:
	@echo "==> Running repository-wide Python, Shell, and Go static analysis..."
	@if command -v ruff >/dev/null 2>&1; then \
		ruff check bigquery-googlesql gcloud tool-skill-engineering kiro-agent; \
		ruff format --check bigquery-googlesql gcloud tool-skill-engineering kiro-agent; \
	fi
	@if command -v shfmt >/dev/null 2>&1; then \
		shfmt -d bigquery-googlesql/scripts conventional-commits/scripts gcloud/scripts gcloud/examples tool-skill-engineering/scripts kiro-agent/install.sh writing/scripts; \
	fi
	@if command -v golangci-lint >/dev/null 2>&1; then \
		(cd writing && golangci-lint run ./...) && \
		(cd bigquery-googlesql/examples && golangci-lint run ./...) && \
		(cd gcloud/examples && golangci-lint run ./...) && \
		(cd tool-skill-engineering/examples && golangci-lint run ./...); \
	fi

## test: Execute all Go, Python, and Shell verification suites
test: test-writing test-bigquery test-tool-skill-engineering test-gcloud test-conventional-commits test-agent test-kiro-agent

test-kiro-agent:
	@echo "==> Running kiro-agent configuration and integrity tests..."
	@$(MAKE) -C kiro-agent test

test-agent:
	@if [ -d agent ]; then \
		echo "==> Running antigravity agent Go tests..."; \
		cd agent && go test -count=1 ./... && go vet ./...; \
	fi

test-writing:
	@echo "==> Running writing verification suite..."
	@bash writing/scripts/verify.sh

test-bigquery:
	@echo "==> Running bigquery-googlesql verification suite..."
	@bash bigquery-googlesql/scripts/verify.sh

test-tool-skill-engineering:
	@echo "==> Running tool-skill-engineering verification checks..."
	@bash tool-skill-engineering/scripts/verify.sh

test-gcloud:
	@echo "==> Running gcloud verification checks..."
	@bash gcloud/scripts/verify.sh

test-conventional-commits:
	@echo "==> Running conventional-commits verification checks..."
	@bash conventional-commits/scripts/verify.sh

## audit: Run stylometric quality gate across all authored documentation files at strict tier
audit: build
	@echo "==> Auditing root and writing documentation (per-register profiles, strict tier)..."
	@writing/scripts/quality_gate.sh README.md writing/README.md writing/references/technical_systems.md writing/resources/metric_cheat_sheet.md writing/benchmarks/rfc_kernel_bypass.md --profile rfc --level strict --workers 8
	@writing/scripts/quality_gate.sh writing/references/scientific_papers.md writing/benchmarks/paper_async_fixed_point.md --profile paper --level strict --workers 8
	@writing/scripts/quality_gate.sh writing/references/guides_tutorials.md writing/benchmarks/tutorial_lockfree_spsc.md --profile tutorial --level strict --workers 8
	@writing/scripts/quality_gate.sh writing/SKILL.md writing/README.md writing/references/global_guidance.md writing/resources/anti_patterns_catalog.md writing/examples/before_after_transformations.md writing/benchmarks/essay_leaky_abstractions.md --profile essay --level strict --workers 8
	@writing/scripts/quality_gate.sh writing/references/conversational_pairing.md writing/benchmarks/chat_socket_starvation.md --profile chat --level strict --workers 8
	@writing/scripts/quality_gate.sh writing/references/briefing_format.md writing/benchmarks/briefing_incident_summary.md --profile briefing --level strict --workers 8
	@echo "==> Auditing bigquery-googlesql documentation (strict tier)..."
	@writing/scripts/quality_gate.sh bigquery-googlesql/references/ bigquery-googlesql/resources/ bigquery-googlesql/SKILL.md bigquery-googlesql/README.md --profile rfc --level strict --workers 8
	@echo "==> Auditing tool-skill-engineering documentation (strict tier)..."
	@writing/scripts/quality_gate.sh tool-skill-engineering/references/ tool-skill-engineering/resources/anti_patterns_catalog.md tool-skill-engineering/SKILL.md tool-skill-engineering/README.md tool-skill-engineering/examples/README.md --profile rfc --level strict --workers 8
	@echo "==> Auditing gcloud documentation (strict tier)..."
	@writing/scripts/quality_gate.sh gcloud/references/ gcloud/resources/anti_patterns_catalog.md gcloud/resources/cheat_sheet.md gcloud/SKILL.md gcloud/README.md gcloud/examples/README.md gcloud/docs/README.md gcloud/docs/INDEX.md --profile rfc --level strict --workers 8
	@echo "==> Auditing conventional-commits documentation (strict tier)..."
	@writing/scripts/quality_gate.sh conventional-commits/SKILL.md conventional-commits/README.md --profile rfc --level strict --workers 8
	@echo "==> Auditing kiro-agent documentation (strict tier)..."
	@$(MAKE) -C kiro-agent audit

## install: Install skills globally into ~/.gemini/config/skills/ and ~/.kiro/
install: install-gemini install-kiro-agent

## install-gemini: Symlink repository skills into ~/.gemini/config/skills/
install-gemini:
	@echo "==> Linking repository skills into $${HOME}/.gemini/config/skills/..."
	@mkdir -p "$${HOME}/.gemini/config/skills"
	@for skill in writing bigquery-googlesql tool-skill-engineering gcloud conventional-commits; do \
		ln -sfn "$(CURDIR)/$$skill" "$${HOME}/.gemini/config/skills/$$skill"; \
		echo "  Linked skill: $${HOME}/.gemini/config/skills/$$skill -> $(CURDIR)/$$skill"; \
	done

## install-kiro: Build and install Kiro 1.x agent configuration (MCP-based daemon)
install-kiro: build-agent
	@echo "==> Installing Kiro 1.x Antigravity agent configuration (MCP)..."
	@agent/bin/antigravity-agent install --workspace . --global=true

## install-kiro-agent: Install native no-MCP Kiro custom agent and steering
install-kiro-agent:
	@echo "==> Installing native no-MCP Antigravity agent configuration..."
	@bash kiro-agent/install.sh

## help: Display available targets
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  all           Run clean, build, lint, test, and audit"
	@echo "  clean         Remove build artifacts, bytecode, and quality_gate caches"
	@echo "  build         Compile writing/bin/quality_gate from Go sources"
	@echo "  lint          Run ruff, shfmt, and golangci-lint across all modules"
	@echo "  test          Execute all Go, Python, and Shell verification suites"
	@echo "  audit         Audit all authored documentation at strict tier via quality_gate"
	@echo "  install       Install skills globally into ~/.gemini/config/skills/ and ~/.kiro/"
	@echo "  help          Show this help message"
