# Repository notes

- This is a Markdown DevOps course with a shared running example: `app/` is a Python FastAPI API backed by PostgreSQL; course chapters live in `chapters/` and the roadmap is `README.md`.
- Run commands from the course root (`devops-masterclass/` inside the Masterclasses monorepo) unless a chapter explicitly changes directory. The app's Compose file is `app/compose.yaml`, so use `docker compose -f app/compose.yaml ...` from the root.
- Local app startup is `docker compose -f app/compose.yaml up --build`; teardown is `docker compose -f app/compose.yaml down`. Adding `-v` deletes the local database volume.
- Treat cloud deployment steps as potentially billable. Course material must include cost notice and teardown for AWS resources; never add real credentials or secrets to files.
- For current documentation research when web search API access is unavailable, use `dokobot read --local` as documented in `SKILL.md`. Verify claims against the official source page; search snippets alone are insufficient.
- The chapter links currently describe the intended course structure. Update `README.md` links when adding or renaming chapters, and distinguish locally tested commands from cloud steps that were not run.
- `INSTALL.md` documents the no-local-install Codespaces route and Ubuntu installation route; `solutions/assignments.md` contains the cross-chapter assignments and review questions.
- `web/` is a separate static reader for the Markdown files. Serve it from the course root (`devops-masterclass/` inside the Masterclasses monorepo) with `python -m http.server 8080 --bind 0.0.0.0`; it is not the course source of truth.
