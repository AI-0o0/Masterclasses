# Persistent Notes API reference

The API stores notes in PostgreSQL through pgxpool. Migrations are versioned SQL files and are applied separately from the API process. The example pins pgx v5.7.6 and Testcontainers v0.38.0; both module directives support Go 1.23.

Install the migration CLI at the reviewed version and apply the schema to a disposable development database:

~~~bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3
export DATABASE_URL='postgres://course:course-test@localhost:5432/course_dev?sslmode=disable'
migrate -path ./migrations -database "$DATABASE_URL" up
~~~

Start the service and try the CRUD routes:

~~~bash
go run ./cmd/notes
curl -i -X POST http://localhost:8080/v1/notes -H 'Content-Type: application/json' -d '{"title":"Quarterly close","body":"Review settlement file"}'
curl -i 'http://localhost:8080/v1/notes?limit=20&offset=0'
~~~

Run fast tests without Docker, then opt into the disposable PostgreSQL integration test:

~~~bash
go test ./...
RUN_TESTCONTAINERS=1 go test ./internal/postgres -run TestRepositoryPostgres -count=1
~~~

The integration test starts a temporary PostgreSQL container and applies the migration. If DATABASE_URL is set, use it only for manual development against a disposable test database; the automated test does not mutate that URL.
