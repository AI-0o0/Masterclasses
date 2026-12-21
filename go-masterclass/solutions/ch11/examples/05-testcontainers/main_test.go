package integration

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestDisposablePostgres(t *testing.T) {
	if os.Getenv("RUN_TESTCONTAINERS") != "1" {
		t.Skip("set RUN_TESTCONTAINERS=1 to run Docker integration")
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
	code, output, err := container.Exec(ctx, []string{"psql", "-U", "course", "-d", "course_test", "-Atc", "select 6 * 7"}, tcexec.Multiplexed())
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 {
		t.Fatalf("psql exit code = %d", code)
	}
	result, err := io.ReadAll(output)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(result)) != "42" {
		t.Fatalf("query output = %q", result)
	}
}
