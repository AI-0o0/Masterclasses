package postgres

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestRepositoryPostgres(t *testing.T) {
	if os.Getenv("RUN_TESTCONTAINERS") != "1" {
		t.Skip("set RUN_TESTCONTAINERS=1 with Docker available")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	container, err := testcontainers.Run(ctx, "postgres:16-alpine",
		testcontainers.WithEnv(map[string]string{"POSTGRES_USER": "course", "POSTGRES_PASSWORD": "course-test", "POSTGRES_DB": "course_test"}),
		testcontainers.WithExposedPorts("5432/tcp"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(75*time.Second)),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Errorf("terminate PostgreSQL: %v", err)
		}
	})
	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}
	dsn := fmt.Sprintf("postgres://course:course-test@%s:%s/course_test?sslmode=disable", host, port.Port())
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	migration, err := os.ReadFile("../../migrations/000001_create_notes.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range strings.Split(string(migration), ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("apply migration: %v", err)
		}
	}
	repository := New(pool)
	created, err := repository.Create(ctx, "Quarterly close", "Review settlement file")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := repository.Get(ctx, created.ID)
	if err != nil || loaded.Title != created.Title {
		t.Fatalf("Get = %#v, %v", loaded, err)
	}
	updated, err := repository.Update(ctx, created.ID, "Close reviewed", "Approved")
	if err != nil || updated.Title != "Close reviewed" {
		t.Fatalf("Update = %#v, %v", updated, err)
	}
	listed, err := repository.List(ctx, 10, 0)
	if err != nil || len(listed) != 1 {
		t.Fatalf("List = %#v, %v", listed, err)
	}
	if err := repository.Delete(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := repository.Delete(ctx, created.ID); err == nil {
		t.Fatal("second delete should report missing note")
	}
	if _, err := repository.Get(ctx, created.ID); err == nil {
		t.Fatal("deleted note should not be found")
	}
}

func TestRepositoryRejectsInvalidPage(t *testing.T) {
	pool, err := pgxpool.New(context.Background(), "postgres://course:course-test@127.0.0.1:1/course_test?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	repository := New(pool)
	if _, err := repository.List(context.Background(), 0, 0); err == nil {
		t.Fatal("expected invalid limit")
	}
	if _, err := repository.List(context.Background(), 10, -1); err == nil {
		t.Fatal("expected invalid offset")
	}
}
