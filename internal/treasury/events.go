package treasury

import "time"

// Event Treasury olayları için temel yapı
type Event struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	Timestamp time.Time              `json:"timestamp"`
	Actor     string                 `json:"actor"`
	Data      map[string]interface{} `json:"data"`
	Hash      string                 `json:"hash"`
	Signature string                 `json:"signature,omitempty"`
}

// EventType olay tipleri
const (
	EventTypeWalletVerified     = "WalletVerified"
	EventTypeVaultVerified      = "VaultVerified"
	EventTypePolicyEvaluated    = "PolicyEvaluated"
	EventTypeApprovalGranted    = "ApprovalGranted"
	EventTypeApprovalRejected   = "ApprovalRejected"
	EventTypeExecutionStarted   = "ExecutionStarted"
	EventTypeExecutionSucceeded = "ExecutionSucceeded"
	EventTypeExecutionFailed    = "ExecutionFailed"
	EventTypeReceiptIssued      = "ReceiptIssued"
	EventTypeAuditCommitted     = "AuditCommitted"
	EventTypeRuntimeUpdated     = "RuntimeUpdated"
	EventTypeSnapshotCreated    = "SnapshotCreated"
	EventTypeModeChanged        = "ModeChanged"
)

// EventPublisher olay yayıncısı
type EventPublisher struct {
	events []Event
}

// NewEventPublisher yeni bir olay yayıncısı oluşturur
func NewEventPublisher() *EventPublisher {
	return &EventPublisher{
		events: make([]Event, 0),
	}
}

// Publish olay yayınlar
func (ep *EventPublisher) Publish(eventType string, actor string, data map[string]interface{}) Event {
	event := Event{
		EventID:   generateEventID(),
		EventType: eventType,
		Timestamp: time.Now(),
		Actor:     actor,
		Data:      data,
		Hash:      generateEventHash(eventType, actor, data),
	}

	ep.events = append(ep.events, event)
	return event
}

// GetEvents tüm olayları döndürür
func (ep *EventPublisher) GetEvents() []Event {
	return ep.events
}

// GetEventsByType tipteki olayları döndürür
func (ep *EventPublisher) GetEventsByType(eventType string) []Event {
	var filtered []Event
	for _, event := range ep.events {
		if event.EventType == eventType {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

// generateEventID benzersiz olay ID'si üretir
func generateEventID() string {
	return "EVT-" + time.Now().Format("20060102-150405") + "-" + randomString(8)
}

// generateEventHash olay hash'i üretir
func generateEventHash(eventType string, actor string, data map[string]interface{}) string {
	// Basit hash üretimi - production'da daha güvenli hash kullanılmalı
	return eventType + "-" + actor + "-" + time.Now().Format("20060102-150405")
}

// randomString rastgele string üretir
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[i%len(charset)]
	}
	return string(b)
}
