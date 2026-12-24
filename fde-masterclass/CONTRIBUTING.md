# Contributing

## Local setup

Use Python 3.13.5 or a compatible Python 3 installation. No Python package is required for the core course checks.

```powershell
python --version
python world/generate.py --output world/generated --seed 20261223
bash scripts/verify.sh
```

To preview the browser reader:

```powershell
python -m http.server 8080 --bind 127.0.0.1
```

Open `http://127.0.0.1:8080/web/` and stop the server with Ctrl+C.

## Before opening a pull request

- Run `bash scripts/verify.sh`.
- Run `python scripts/check-placeholders.py` and `python scripts/check-links.py` if you changed course text.
- Keep test data fictional or generated. Never add credentials, customer data or private logs.
- State which checks were run and which optional checks remain unverified.

The Markdown chapters are the source of truth. The browser reader is a separate static view and should stay in sync with chapter paths.

