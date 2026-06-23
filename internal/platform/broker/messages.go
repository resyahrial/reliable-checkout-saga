package broker

type OrderCreated struct {
	OrderID    string `json:"order_id"`
	CustomerID string `json:"customer_id"`
	SagaID     string `json:"saga_id"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
	TraceID    string `json:"trace_id"`
}

type ReserveInventory struct {
	OrderID    string `json:"order_id"`
	CustomerID string `json:"customer_id"`
	SagaID     string `json:"saga_id"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
	TraceID    string `json:"trace_id"`
	SKU        string `json:"sku"`
	Quantity   int32  `json:"quantity"`
}

type InventoryReserved struct {
	OrderID    string `json:"order_id"`
	CustomerID string `json:"customer_id"`
	SagaID     string `json:"saga_id"`
	Amount     int64  `json:"amount"`
	Currency   string `json:"currency"`
	TraceID    string `json:"trace_id"`
	SKU        string `json:"sku"`
	Quantity   int32  `json:"quantity"`
}

type AuthorizePayment struct {
	OrderID        string `json:"order_id"`
	CustomerID     string `json:"customer_id"`
	SagaID         string `json:"saga_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	TraceID        string `json:"trace_id"`
	IdempotencyKey string `json:"idempotency_key"`
}

type PaymentAuthorized struct {
	PaymentID      string `json:"payment_id"`
	OrderID        string `json:"order_id"`
	CustomerID     string `json:"customer_id"`
	SagaID         string `json:"saga_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	TraceID        string `json:"trace_id"`
	IdempotencyKey string `json:"idempotency_key"`
}

type CapturePayment struct {
	PaymentID      string `json:"payment_id"`
	OrderID        string `json:"order_id"`
	CustomerID     string `json:"customer_id"`
	SagaID         string `json:"saga_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	TraceID        string `json:"trace_id"`
	IdempotencyKey string `json:"idempotency_key"`
}

type PaymentCaptured struct {
	PaymentID      string `json:"payment_id"`
	OrderID        string `json:"order_id"`
	CustomerID     string `json:"customer_id"`
	SagaID         string `json:"saga_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	TraceID        string `json:"trace_id"`
	IdempotencyKey string `json:"idempotency_key"`
}

type RecordLedgerEntry struct {
	PaymentID      string `json:"payment_id"`
	OrderID        string `json:"order_id"`
	CustomerID     string `json:"customer_id"`
	SagaID         string `json:"saga_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	TraceID        string `json:"trace_id"`
	IdempotencyKey string `json:"idempotency_key"`
}

type LedgerEntryRecorded struct {
	PaymentID      string `json:"payment_id"`
	OrderID        string `json:"order_id"`
	CustomerID     string `json:"customer_id"`
	SagaID         string `json:"saga_id"`
	Amount         int64  `json:"amount"`
	Currency       string `json:"currency"`
	TraceID        string `json:"trace_id"`
	IdempotencyKey string `json:"idempotency_key"`
}

type ConfirmOrder struct {
	OrderID    string `json:"order_id"`
	CustomerID string `json:"customer_id"`
	SagaID     string `json:"saga_id"`
	TraceID    string `json:"trace_id"`
}

type OrderConfirmed struct {
	OrderID    string `json:"order_id"`
	CustomerID string `json:"customer_id"`
	SagaID     string `json:"saga_id"`
	TraceID    string `json:"trace_id"`
}

type SendNotification struct {
	OrderID    string `json:"order_id"`
	CustomerID string `json:"customer_id"`
	SagaID     string `json:"saga_id"`
	TraceID    string `json:"trace_id"`
}

type NotificationSent struct {
	OrderID        string `json:"order_id"`
	CustomerID     string `json:"customer_id"`
	SagaID         string `json:"saga_id"`
	TraceID        string `json:"trace_id"`
	NotificationID string `json:"notification_id"`
}
