package domain

import "fmt"

type State string

const (
	StateStarted             State  = "started"
	StateReservingInventory  State  = "reserving_inventory"
	StateInventoryReserved   State  = "inventory_reserved"
	StateAuthorizingPayment  State  = "authorizing_payment"
	StatePaymentAuthorized   State  = "payment_authorized"
	StateCapturingPayment    State  = "capturing_payment"
	StatePaymentCaptured     State  = "payment_captured"
	StateRecordingLedger     State  = "recording_ledger"
	StateLedgerRecorded      State  = "ledger_recorded"
	StateCompleted           State  = "completed"
	SagaStatusInProgress     string = "in_progress"
	SagaStepStatusInProgress string = "in_progress"
	SagaStepStatusCompleted  string = "completed"
)

var baselineTransitions = map[State]State{
	StateStarted:            StateReservingInventory,
	StateReservingInventory: StateInventoryReserved,
	StateInventoryReserved:  StateAuthorizingPayment,
	StateAuthorizingPayment: StatePaymentAuthorized,
	StatePaymentAuthorized:  StateCapturingPayment,
	StateCapturingPayment:   StatePaymentCaptured,
	StatePaymentCaptured:    StateRecordingLedger,
	StateRecordingLedger:    StateLedgerRecorded,
	StateLedgerRecorded:     StateCompleted,
}

func (s State) CanTransitionTo(next State) error {
	want, ok := baselineTransitions[s]
	if !ok {
		return fmt.Errorf("state %q has no supported transitions", s)
	}

	if want != next {
		return fmt.Errorf("state %q cannot transition to %q", s, next)
	}

	return nil
}

func (s State) Valid() bool {
	if s == StateCompleted {
		return true
	}

	_, ok := baselineTransitions[s]
	return ok
}

func StepNameForState(state State) string {
	switch state {
	case StateReservingInventory, StateInventoryReserved:
		return "ReserveInventory"
	case StateAuthorizingPayment, StatePaymentAuthorized:
		return "AuthorizePayment"
	case StateCapturingPayment, StatePaymentCaptured:
		return "CapturePayment"
	case StateRecordingLedger, StateLedgerRecorded:
		return "RecordLedgerEntry"
	case StateCompleted:
		return "ConfirmOrder"
	default:
		return "StartSaga"
	}
}
