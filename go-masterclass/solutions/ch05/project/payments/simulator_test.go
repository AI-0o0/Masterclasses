package payments

import "testing"

type fakeMethod struct{ calledWith int64 }

func (fake *fakeMethod) MethodName() string { return "test" }
func (fake *fakeMethod) Pay(amount int64) (Receipt, error) {
	fake.calledWith = amount
	return Receipt{Method: "test", AmountCents: amount, TotalCents: amount}, nil
}

func TestStrategies(t *testing.T) {
	tests := []struct {
		name               string
		method             PaymentMethod
		amount, fee, total int64
	}{{"card", Card{}, 10000, 250, 10250}, {"bank", BankTransfer{}, 10000, 0, 10000}, {"credit", StoreCredit{}, 2500, 0, 2500}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := (Simulator{}).Process(tt.method, tt.amount)
			if err != nil {
				t.Fatal(err)
			}
			if got.FeeCents != tt.fee || got.TotalCents != tt.total {
				t.Fatalf("receipt=%+v", got)
			}
		})
	}
}
func TestSimulatorDelegatesToFake(t *testing.T) {
	fake := &fakeMethod{}
	got, err := (Simulator{}).Process(fake, 4200)
	if err != nil {
		t.Fatal(err)
	}
	if fake.calledWith != 4200 || got.Method != "test" {
		t.Fatalf("delegation failed: called=%d receipt=%+v", fake.calledWith, got)
	}
}
func TestInvalidAmountsAndOverflow(t *testing.T) {
	if _, err := (Simulator{}).Process(Card{}, 0); err == nil {
		t.Fatal("expected zero amount error")
	}
	if _, err := (Simulator{}).Process(Card{}, int64(^uint64(0)>>1)); err == nil {
		t.Fatal("expected fee overflow")
	}
	if _, err := (Simulator{}).Process(nil, 100); err == nil {
		t.Fatal("expected nil method error")
	}
}
func TestReceiptString(t *testing.T) {
	got := (Receipt{Method: "card", AmountCents: 10000, FeeCents: 250, TotalCents: 10250}).String()
	want := "card: amount=10000 cents fee=250 cents total=10250 cents"
	if got != want {
		t.Fatalf("String()=%q want %q", got, want)
	}
}
