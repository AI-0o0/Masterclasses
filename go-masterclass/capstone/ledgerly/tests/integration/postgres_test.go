//go:build integration

package integration

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"example.com/ledgerly/internal/platform/database"
	"example.com/ledgerly/internal/repository/postgres"
	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestConcurrentTransfersNeverOverdrawAndBalanceLedger(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: testcontainers.ContainerRequest{Image: "postgres:16-alpine", Env: map[string]string{"POSTGRES_USER": "ledgerly", "POSTGRES_PASSWORD": "ledgerly", "POSTGRES_DB": "ledgerly"}, ExposedPorts: []string{"5432/tcp"}, WaitingFor: wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(90 * time.Second)}, Started: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })
	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}
	url := fmt.Sprintf("postgres://ledgerly:ledgerly@%s:%s/ledgerly?sslmode=disable", host, port.Port())
	pool, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	store := postgres.New(pool)
	principal, err := store.Register(ctx, uuid.NewString(), uuid.NewString(), "Parallel settlement", "ops@example.test", "argon2-test-hash")
	if err != nil {
		t.Fatal(err)
	}
	source, replayed, err := store.CreateAccount(ctx, principal, "USD", 500, "funding-key-0001", "funding")
	if err != nil {
		t.Fatal(err)
	}
	if replayed {
		t.Fatal("first account creation unexpectedly replayed")
	}
	sourceReplay, replayed, err := store.CreateAccount(ctx, principal, "USD", 500, "funding-key-0001", "funding-retry")
	if err != nil || !replayed || sourceReplay.ID != source.ID {
		t.Fatalf("account idempotency replay=%+v replayed=%t err=%v", sourceReplay, replayed, err)
	}
	destination, _, err := store.CreateAccount(ctx, principal, "USD", 0, "destination-key-0001", "destination")
	if err != nil {
		t.Fatal(err)
	}
	// Customer reads must include the opening-balance funding transfer even
	// though its contra account is internal to the organization.
	customer := principal
	customer.Role = "customer"
	var fundingTransferID string
	if err := pool.QueryRow(ctx, "SELECT transfer_id::text FROM idempotency_keys WHERE organization_id=$1 AND route='POST /v1/accounts' AND key='funding-key-0001'", principal.OrganizationID).Scan(&fundingTransferID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetTransfer(ctx, customer, fundingTransferID); err != nil {
		t.Fatalf("customer cannot read own funding transfer: %v", err)
	}
	history, _, err := store.Transactions(ctx, customer, source.ID, nil, 50)
	if err != nil || len(history) != 1 || history[0].ID != fundingTransferID {
		t.Fatalf("customer funding history=%+v err=%v", history, err)
	}
	var successes atomic.Int64
	var waitGroup sync.WaitGroup
	for i := 0; i < 100; i++ {
		i := i
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			key := fmt.Sprintf("parallel-transfer-%03d", i)
			input := postgres.TransferInput{Principal: principal, FromAccountID: source.ID, ToAccountID: destination.ID, Currency: "USD", AmountMinor: 10, Key: key, RequestID: uuid.NewString(), Fingerprint: postgres.RequestFingerprint(source.ID, destination.ID, "USD", 10)}
			_, _, err := store.Transfer(ctx, input)
			if err == nil {
				successes.Add(1)
			} else if err != postgres.ErrOverdraft {
				t.Errorf("transfer %d: %v", i, err)
			}
		}()
	}
	waitGroup.Wait()
	if got := successes.Load(); got != 50 {
		t.Fatalf("successful transfers=%d want 50", got)
	}
	var sourceBalance, destinationBalance int64
	if err := pool.QueryRow(ctx, "SELECT available_minor FROM accounts WHERE id=$1", source.ID).Scan(&sourceBalance); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "SELECT available_minor FROM accounts WHERE id=$1", destination.ID).Scan(&destinationBalance); err != nil {
		t.Fatal(err)
	}
	if sourceBalance != 0 || destinationBalance != 500 {
		t.Fatalf("balances source=%d destination=%d", sourceBalance, destinationBalance)
	}
	var transferCount, postingCount int64
	var debitTotal, creditTotal int64
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM transfers").Scan(&transferCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*),COALESCE(sum(amount_minor) FILTER(WHERE side='debit'),0),COALESCE(sum(amount_minor) FILTER(WHERE side='credit'),0) FROM ledger_entries").Scan(&postingCount, &debitTotal, &creditTotal); err != nil {
		t.Fatal(err)
	}
	if transferCount != 51 || postingCount != 102 || debitTotal != creditTotal {
		t.Fatalf("transfers=%d postings=%d debit=%d credit=%d", transferCount, postingCount, debitTotal, creditTotal)
	}
	var replayKey, originalID string
	if err := pool.QueryRow(ctx, "SELECT key,transfer_id::text FROM idempotency_keys WHERE organization_id=$1 AND route='POST /v1/transfers' LIMIT 1", principal.OrganizationID).Scan(&replayKey, &originalID); err != nil {
		t.Fatal(err)
	}
	replayInput := postgres.TransferInput{Principal: principal, FromAccountID: source.ID, ToAccountID: destination.ID, Currency: "USD", AmountMinor: 10, Key: replayKey, RequestID: "replay", Fingerprint: postgres.RequestFingerprint(source.ID, destination.ID, "USD", 10)}
	replayedTransfer, replayed, err := store.Transfer(ctx, replayInput)
	if err != nil || !replayed || replayedTransfer.ID != originalID {
		t.Fatalf("transfer replay=%+v replayed=%t err=%v", replayedTransfer, replayed, err)
	}
	replayInput.AmountMinor = 11
	replayInput.Fingerprint = postgres.RequestFingerprint(source.ID, destination.ID, "USD", 11)
	if _, _, err := store.Transfer(ctx, replayInput); err != postgres.ErrConflict {
		t.Fatalf("changed payload error=%v", err)
	}
	unbalanced, projectionMismatch, err := store.Reconcile(ctx)
	if err != nil || unbalanced != 0 || projectionMismatch != 0 {
		t.Fatalf("reconciliation unbalanced=%d projection=%d err=%v", unbalanced, projectionMismatch, err)
	}
	input := postgres.TransferInput{Principal: principal, FromAccountID: source.ID, ToAccountID: destination.ID, Currency: "USD", AmountMinor: 1, Key: "replay-key-0001", RequestID: "retry", Fingerprint: postgres.RequestFingerprint(source.ID, destination.ID, "USD", 1)}
	_, _, err = store.Transfer(ctx, input)
	if err != postgres.ErrOverdraft {
		t.Fatalf("expected overdraft after exhaustion, got %v", err)
	}
}
