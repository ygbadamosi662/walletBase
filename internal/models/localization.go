package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// LocalizationStatus represents the lifecycle state of a LocalizationIntegration.
type LocalizationStatus string

const (
	LocalizationStatusDraft              LocalizationStatus = "draft"
	LocalizationStatusPendingAcceptance  LocalizationStatus = "pending_acceptance"
	LocalizationStatusEffective          LocalizationStatus = "effective"
	LocalizationStatusSuspended          LocalizationStatus = "suspended"
	LocalizationStatusTerminatedSettling LocalizationStatus = "terminated_settling"
	LocalizationStatusCompleted          LocalizationStatus = "completed"
)

// PurchasingArrangement identifies whether a Localization Position purchase is prepaid or postpaid.
type PurchasingArrangement string

const (
	PurchasingArrangementPrepaid  PurchasingArrangement = "prepaid"
	PurchasingArrangementPostpaid PurchasingArrangement = "postpaid"
)

// IsValid returns true when the purchasing arrangement is recognised.
func (a PurchasingArrangement) IsValid() bool {
	return a == PurchasingArrangementPrepaid || a == PurchasingArrangementPostpaid
}

// DirectionTerms defines the accepted commercial terms for one purchasing direction.
type DirectionTerms struct {
	AllowPrepaid           bool            `json:"allow_prepaid"`
	AllowPostpaid          bool            `json:"allow_postpaid"`
	MinPostpaidPurchase    decimal.Decimal `json:"min_postpaid_purchase"`
	MaxOutstandingPostpaid decimal.Decimal `json:"max_outstanding_postpaid"`
}

// IntegrationTerms holds accepted commercial terms for both directions of an integration.
type IntegrationTerms struct {
	AToB DirectionTerms `json:"a_to_b"`
	BToA DirectionTerms `json:"b_to_a"`
}

// LocalizationOnboard is a reusable membership collection of WalletBase individual wallet holders.
type LocalizationOnboard struct {
	ID          string    `json:"id"`
	DomainID    string    `json:"domain_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LocalizationOnboardMember links an individual WalletBase wallet holder to a LocalizationOnboard.
type LocalizationOnboardMember struct {
	ID        string    `json:"id"`
	OnboardID string    `json:"onboard_id"`
	WalletID  string    `json:"wallet_id"`
	HolderID  string    `json:"holder_id"`
	AddedAt   time.Time `json:"added_at"`
}

// LocalizationIntegration represents a bilateral commercial agreement between two Domains.
type LocalizationIntegration struct {
	ID                     string             `json:"id"`
	DomainAID              string             `json:"domain_a_id"`
	DomainBID              string             `json:"domain_b_id"`
	OnboardID              string             `json:"onboard_id"`
	AllowAToB              bool               `json:"allow_a_to_b"`
	AllowBToA              bool               `json:"allow_b_to_a"`
	Terms                  IntegrationTerms   `json:"terms"`
	Status                 LocalizationStatus `json:"status"`
	AcceptedByA            bool               `json:"accepted_by_a"`
	AcceptedByB            bool               `json:"accepted_by_b"`
	AcceptedAAt            *time.Time         `json:"accepted_a_at,omitempty"`
	AcceptedBAt            *time.Time         `json:"accepted_b_at,omitempty"`
	TerminationProposedByA bool               `json:"termination_proposed_by_a"`
	TerminationProposedByB bool               `json:"termination_proposed_by_b"`
	LastReactivatedAt      *time.Time         `json:"last_reactivated_at,omitempty"`
	TerminatedAt           *time.Time         `json:"terminated_at,omitempty"`
	CompletedAt            *time.Time         `json:"completed_at,omitempty"`
	CreatedAt              time.Time          `json:"created_at"`
	UpdatedAt              time.Time          `json:"updated_at"`
}

// AmendmentStatus represents the state of a proposed commercial amendment.
type AmendmentStatus string

const (
	AmendmentStatusPending  AmendmentStatus = "pending"
	AmendmentStatusAccepted AmendmentStatus = "accepted"
	AmendmentStatusRejected AmendmentStatus = "rejected"
)

// LocalizationAmendment represents a proposed change to an integration's commercial terms.
type LocalizationAmendment struct {
	ID                 string           `json:"id"`
	IntegrationID      string           `json:"integration_id"`
	ProposedByDomainID string           `json:"proposed_by_domain_id"`
	Terms              IntegrationTerms `json:"terms"`
	AcceptedByA        bool             `json:"accepted_by_a"`
	AcceptedByB        bool             `json:"accepted_by_b"`
	Status             AmendmentStatus  `json:"status"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

// LocalizationPurchasingConfig holds a purchasing domain's automatic postpaid replenishment settings.
type LocalizationPurchasingConfig struct {
	ID                  string          `json:"id"`
	IntegrationID       string          `json:"integration_id"`
	PurchasingDomainID  string          `json:"purchasing_domain_id"`
	SellingDomainID     string          `json:"selling_domain_id"`
	AutoPostpaidEnabled bool            `json:"auto_postpaid_enabled"`
	ReplenishAmount     decimal.Decimal `json:"replenish_amount"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// LocalizationPurchase records a Position purchased under a LocalizationIntegration.
type LocalizationPurchase struct {
	ID                 string                `json:"id"`
	IntegrationID      string                `json:"integration_id"`
	PurchasingDomainID string                `json:"purchasing_domain_id"`
	SellingDomainID    string                `json:"selling_domain_id"`
	IntegratedWalletID string                `json:"integrated_wallet_id"`
	PositionID         string                `json:"position_id"`
	Arrangement        PurchasingArrangement `json:"arrangement"`
	Quantity           decimal.Decimal       `json:"quantity"`
	CreatedAt          time.Time             `json:"created_at"`
}

// PostpaidObligationSummary reports outstanding postpaid debt and remaining capacity.
type PostpaidObligationSummary struct {
	IntegrationID        string          `json:"integration_id"`
	PurchasingDomainID   string          `json:"purchasing_domain_id"`
	SellingDomainID      string          `json:"selling_domain_id"`
	OutstandingAmount    decimal.Decimal `json:"outstanding_amount"`
	MaxOutstandingAmount decimal.Decimal `json:"max_outstanding_amount"`
	RemainingCapacity    decimal.Decimal `json:"remaining_capacity"`
}
