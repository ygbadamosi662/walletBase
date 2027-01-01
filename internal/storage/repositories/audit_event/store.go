package audit_event

import (
	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
)

// AuditEventStore defines persistence operations for AuditEvents.
type AuditEventStore interface {
	repositories.BaseRepo[
		string,
		SaveAuditEventDTO,
		AuditEventFilter,
		*models.AuditEvent,
	]
}
