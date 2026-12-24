```text
fde-masterclass/
├── README.md                           # roadmap, setup, skills checklist
├── COURSE_PLAN.md                      # curriculum sequence and completion gates
├── STYLE.md                            # detailed authoring and lab standards
├── PROGRESS.md                         # environment and evidence ledger
├── VERIFY_LOCALLY.md                   # local/Azure optional verification
├── SOURCES.md                           # source discipline and claim references
├── GLOSSARY.md                          # course terminology
├── calc/
│   ├── planning-range.json               # audit inputs for combined bounds
│   ├── planning-range-min.json           # lower study-hour estimate
│   └── planning-range-max.json           # upper study-hour estimate
├── scripts/
│   ├── verify.sh                         # top-level offline verification entry point
│   ├── check-world.py                    # deterministic generator/contract test
│   ├── check-artifacts.py                # template heading and field checks
│   ├── check-math.py                     # calculation recomputation/prose checks
│   ├── check-links.py / check-links.sh    # relative Markdown link and code fence checks
│   ├── check-structure.py / .sh           # chapter and case-study order checks
│   ├── check-diagrams.py / .sh             # Mermaid parser availability/validation
│   └── check-placeholders.py              # learner-facing unfinished marker scan
├── templates/                            # ten machine-checkable customer artifact templates
├── world/
│   ├── README.md                         # synthetic-world v1 draft interface
│   ├── generate.py                       # deterministic standard-library fixture generator
│   ├── mock_api.py                       # loopback-only API fixture
│   ├── llm_client.py                     # deterministic stub and optional-adapter guard
│   ├── test_world.py                     # generator, schema, data and safety tests
│   ├── test_mock_api.py                  # live localhost mock API contract tests
│   └── generated/                        # generated fictional customer data and defect manifest
├── chapters/                             # ordered chapters; not yet authored
├── labs/                                 # per-chapter executable labs; not yet authored
├── solutions/                            # reference implementations/artifacts; not yet authored
├── exercises/                            # learner prompts; not yet authored
└── capstone/northwind-engagement/         # capstone; not yet authored
```

## Frozen world interface v1

- **Generation:** `python world/generate.py --output <directory> --seed 20261223`; generator uses only standard library. Regenerate instead of editing generated files.
- **Fixture outputs:** `finance_export.csv`, `customers_latin1.tsv`, `ledger_fixed_width.dat`, `ledgerly.sqlite`, `file_drop/*.ready`, `file_drop/*.uploading`, `corpus/*.txt`, `corpus/known_answers.json`, `defects.json`, and `SHA256SUMS.json`.
- **Defect manifest:** schema version 1; top-level `seed`, `fictional_data_only`, and `defects`; each defect includes stable ID, relative file, kind, and expected detection. D01–D12 describe BOM, locale number, duplicate, sentinel/null, encoding, fixed width, soft delete, split payment, orphan, amount gap, partial file, and indirect prompt injection.
- **SQLite schema:** `billing_invoice` and `payment_record`, integer minor-unit amounts and explicit currency. Dataset is intentionally synthetic and small; it is not a performance benchmark.
- **Mock API:** `python world/mock_api.py --port 8765`; binds only to `127.0.0.1`. Health `/health`; `/v1/payments?page=N&page_size=2`, requires training-only bearer token `training-token`. `X-Test-Flake: N` creates deterministic 503 failures per `X-Client-Id`; `version=v2` renames `amount_minor` to `amount_cents`. Never expose beyond loopback.
- **File drop:** `.ready` suffix is the completion boundary; `.uploading` must not be consumed.
- **LLM boundary:** `LLMClient` protocol / `StubLLMClient`; tests and expected output use stub only. It validates application orchestration, not model truth or quality. Real provider implementation is not part of the frozen baseline.
- **Test contract:** `python scripts/check-world.py`, `python world/test_mock_api.py`, and `python -m unittest discover -s . -p 'test_*.py' -v` must pass before chapter labs rely on the interface.
