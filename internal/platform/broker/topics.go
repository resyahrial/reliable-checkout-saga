package broker

const (
	TopicOrderCreated        = "orders.events.created"
	TopicReserveInventory    = "inventory.commands.reserve"
	TopicInventoryReserved   = "inventory.events.reserved"
	TopicAuthorizePayment    = "payment.commands.authorize"
	TopicPaymentAuthorized   = "payment.events.authorized"
	TopicCapturePayment      = "payment.commands.capture"
	TopicPaymentCaptured     = "payment.events.captured"
	TopicRecordLedgerEntry   = "ledger.commands.record"
	TopicLedgerEntryRecorded = "ledger.events.recorded"
	TopicConfirmOrder        = "orders.commands.confirm"
	TopicOrderConfirmed      = "orders.events.confirmed"
	TopicSendNotification    = "notification.commands.send"
	TopicNotificationSent    = "notification.events.sent"
	MetadataTraceID          = "trace_id"
	MetadataCorrelationID    = "correlation_id"
)
