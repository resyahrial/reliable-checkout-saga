package domain

import "testing"

func TestStateAllowsBaselineHappyPathTransitions(t *testing.T) {
	t.Parallel()

	transitions := []struct {
		from State
		to   State
	}{
		{from: StateStarted, to: StateReservingInventory},
		{from: StateReservingInventory, to: StateInventoryReserved},
		{from: StateInventoryReserved, to: StateAuthorizingPayment},
		{from: StateAuthorizingPayment, to: StatePaymentAuthorized},
		{from: StatePaymentAuthorized, to: StateCapturingPayment},
		{from: StateCapturingPayment, to: StatePaymentCaptured},
		{from: StatePaymentCaptured, to: StateRecordingLedger},
		{from: StateRecordingLedger, to: StateLedgerRecorded},
		{from: StateLedgerRecorded, to: StateCompleted},
	}

	for _, tc := range transitions {
		tc := tc
		t.Run(string(tc.from)+"_to_"+string(tc.to), func(t *testing.T) {
			t.Parallel()

			if err := tc.from.CanTransitionTo(tc.to); err != nil {
				t.Fatalf("CanTransitionTo(%q) error = %v", tc.to, err)
			}
		})
	}
}

func TestStateRejectsSkippedTransition(t *testing.T) {
	t.Parallel()

	err := StateStarted.CanTransitionTo(StateInventoryReserved)
	if err == nil {
		t.Fatal("CanTransitionTo() error = nil, want error")
	}
}

func TestStateRejectsUnsupportedTargetState(t *testing.T) {
	t.Parallel()

	err := StateCompleted.CanTransitionTo(State("failed"))
	if err == nil {
		t.Fatal("CanTransitionTo() error = nil, want error")
	}
}
