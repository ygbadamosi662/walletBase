package audit_event

import "encoding/json"

// SaveAuditEventDTO carries fields for recording an immutable AuditEvent.
type SaveAuditEventDTO struct {
	ID           string          `json:"id"`
	CreatorID    *string         `json:"creator_id,omitempty"`
	DomainID     *string         `json:"domain_id,omitempty"`
	ResourceType string          `json:"resource_type"`
	ResourceID   *string         `json:"resource_id,omitempty"`
	Operation    string          `json:"operation"`
	ActorType    string          `json:"actor_type"`
	ActorID      string          `json:"actor_id"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
}

// AuditEventFilter defines filtering and pagination for listing AuditEvents.
type AuditEventFilter struct {
	CreatorID    string `json:"creator_id"`
	DomainID     string `json:"domain_id"`
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
	Operation    string `json:"operation"`
	Page         int    `json:"page"`
	Size         int    `json:"size"`
}
