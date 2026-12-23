.PHONY: build lint test docs audit check verify

build:
	python3 -m compileall -q scripts calc labs tests

lint:
	@set -eu; for script in scripts/*.sh; do bash -n "$$script"; done
	bash scripts/check-shell.sh
	python3 -m ruff check --select E4,E7,E9,F,I scripts calc labs tests
	python3 -m ruff format --check scripts calc labs tests
	python3 -m mypy --strict scripts calc tests
	@set -eu; for lab in labs/*/; do \
		[ -d "$$lab" ] || continue; \
		(cd "$$lab" && python3 -m mypy --strict main.py tests); \
	done

test:
	python3 -m unittest discover -s tests -v
	@set -eu; for lab in labs/*/; do \
		[ -d "$$lab" ] || continue; \
		(cd "$$lab" && python3 -m unittest discover -s tests -v); \
		output=$$(mktemp); trap 'rm -f "$$output"' EXIT HUP INT TERM; \
		(cd "$$lab" && python3 main.py) > "$$output"; \
		diff -u "$$lab/expected-output.txt" "$$output"; \
		rm -f "$$output"; trap - EXIT HUP INT TERM; \
	done

docs:
	python3 scripts/check-math.py
	bash scripts/check-links.sh
	python3 scripts/check-structure.py --present
	bash scripts/check-diagrams.sh

audit:
	npm audit --audit-level=high
	python3 -m pip_audit -r requirements-dev.txt

check: lint build test docs audit

verify:
	bash scripts/verify.sh
