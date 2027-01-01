package models

import (
	"encoding/json"
	"time"
)

// AuditEvent is an immutable record of a domain operation.
type AuditEvent struct {
	ID           string          `json:"id"`
	CreatorID    *string         `json:"creator_id,omitempty"`
	DomainID     *string         `json:"domain_id,omitempty"`
	ResourceType string          `json:"resource_type"`
	ResourceID   *string         `json:"resource_id,omitempty"`
	Operation    string          `json:"operation"`
	ActorType    string          `json:"actor_type"`
	ActorID      string          `json:"actor_id"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
}
