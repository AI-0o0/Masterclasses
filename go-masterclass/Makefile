.PHONY: install-tools format lint build test race integration snippets links vuln check

install-tools:
	GOTOOLCHAIN=auto go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
	GOTOOLCHAIN=auto go install github.com/rhysd/actionlint/cmd/actionlint@v1.7.11

format:
	./scripts/check-format.sh

lint:
	./scripts/check-lint.sh

build:
	./scripts/run-modules.sh build

test:
	./scripts/run-modules.sh test

race:
	./scripts/run-modules.sh race

integration:
	./scripts/integration.sh

snippets:
	./scripts/check-snippets.sh

links:
	python3 ./scripts/check-links.py

vuln:
	./scripts/audit-dependencies.sh

check:
	./scripts/check-format.sh
	./scripts/check-lint.sh
	python3 ./scripts/check-links.py
	./scripts/check-snippets.sh
	./scripts/verify.sh
	./scripts/integration.sh
	./scripts/audit-dependencies.sh
