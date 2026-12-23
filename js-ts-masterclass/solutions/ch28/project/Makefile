.PHONY: verify compose-config up down logs

verify:
	npm run typecheck && npm test && npm run lint && npm run format:check && npm run build

compose-config:
	docker compose config

up:
	docker compose up --build

down:
	docker compose down

logs:
	docker compose logs -f api worker
