.PHONY: init build up down verify integration spec
init:
	@test -f .env || (umask 077; node --input-type=module -e 'import {randomBytes} from "node:crypto"; for(const k of ["JWT_SECRET","WEBHOOK_KEY","PG_PASSWORD","LEDGER_API_PASSWORD","LEDGER_WORKER_PASSWORD"])console.log(k+"="+randomBytes(32).toString(k==="WEBHOOK_KEY"?"base64":"hex"))' > .env)
build:
	cd ../.. && npm run build -w @ledgerly/api -w @ledgerly/worker
up: init
	docker compose build api
	docker compose up --no-build --wait --wait-timeout 100
down:
	docker compose down
verify:
	cd ../.. && npm run verify
integration: build
	node --env-file=.env --test test/integration.test.js
spec: build
	node --env-file=.env apps/api/dist/openapi.js
