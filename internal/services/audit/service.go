package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"wallet-base/internal/models"
	"wallet-base/internal/storage/repositories"
	auditrepo "wallet-base/internal/storage/repositories/audit_event"
)

// RecordInput defines the parameters for recording an audit event.
type RecordInput struct {
	CreatorID    *string
	DomainID     *string
	ResourceType string
	ResourceID   *string
	Operation    string
	ActorType    string
	ActorID      string
	Metadata     map[string]any
}

// Service manages immutable audit event recording and querying.
type Service struct {
	store auditrepo.AuditEventStore
}

// NewService creates a new audit Service.
func NewService(store auditrepo.AuditEventStore) *Service {
	return &Service{store: store}
}

// Record persists an immutable audit event.
func (s *Service) Record(ctx context.Context, in RecordInput) (*models.AuditEvent, error) {
	var meta json.RawMessage
	if len(in.Metadata) > 0 {
		b, err := json.Marshal(in.Metadata)
		if err != nil {
			return nil, fmt.Errorf("marshal audit metadata: %w", err)
		}
		meta = b
	}

	ev, err := s.store.Save(ctx, auditrepo.SaveAuditEventDTO{
		ID:           uuid.NewString(),
		CreatorID:    in.CreatorID,
		DomainID:     in.DomainID,
		ResourceType: in.ResourceType,
		ResourceID:   in.ResourceID,
		Operation:    in.Operation,
		ActorType:    in.ActorType,
		ActorID:      in.ActorID,
		Metadata:     meta,
	})
	if err != nil {
		return nil, fmt.Errorf("record audit event: %w", err)
	}
	return ev, nil
}

// List queries audit events using the provided filter.
func (s *Service) List(ctx context.Context, filter auditrepo.AuditEventFilter) (*repositories.PaginationDTO[*models.AuditEvent], error) {
	return s.store.FindByFilter(ctx, filter)
}
