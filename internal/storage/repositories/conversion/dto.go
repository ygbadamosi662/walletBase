package conversion

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"

	"wallet-base/internal/models"
)

// SaveProviderDTO carries fields for creating or updating a ConversionProvider.
type SaveProviderDTO struct {
	ID                string `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Supported         bool   `json:"supported"`
	MaxRateAgeSeconds int64  `json:"max_rate_age_seconds"`
}

// SaveTrialDTO carries fields for recording an immutable provider trial.
type SaveTrialDTO struct {
	ID                    string           `json:"id"`
	ConversionID          string           `json:"conversion_id"`
	ProviderCode          string           `json:"provider_code"`
	PreferenceOrder       int              `json:"preference_order"`
	Outcome               models.TrialOutcome `json:"outcome"`
	FailureReason         string           `json:"failure_reason,omitempty"`
	ReturnedRate          *decimal.Decimal `json:"returned_rate,omitempty"`
	ProviderRateTimestamp *time.Time       `json:"provider_rate_timestamp,omitempty"`
	ResponseMetadata      json.RawMessage  `json:"response_metadata,omitempty"`
	TrialTimestamp        time.Time        `json:"trial_timestamp"`
}

// SaveConversionDTO carries fields for persisting an immutable Conversion.
type SaveConversionDTO struct {
	ID                       string                     `json:"id"`
	CreatorID                string                     `json:"creator_id"`
	SourceType               models.ConversionValueKind `json:"source_type"`
	SourceID                 string                     `json:"source_id"`
	SourceCode               string                     `json:"source_code"`
	SourceAmount             decimal.Decimal            `json:"source_amount"`
	DestinationType          models.ConversionValueKind `json:"destination_type"`
	DestinationID            string                     `json:"destination_id"`
	DestinationCode          string                     `json:"destination_code"`
	DestinationAmount        *decimal.Decimal           `json:"destination_amount,omitempty"`
	SourceBackingValueUnitID string                     `json:"source_backing_value_unit_id,omitempty"`
	SourceBackingAmount      *decimal.Decimal           `json:"source_backing_amount,omitempty"`
	DestBackingValueUnitID   string                     `json:"dest_backing_value_unit_id,omitempty"`
	DestBackingAmount        *decimal.Decimal           `json:"dest_backing_amount,omitempty"`
	DomainContextID          *string                    `json:"domain_context_id,omitempty"`
	CapturedPreferences      []string                   `json:"captured_preferences"`
	ProviderUsed             string                     `json:"provider_used,omitempty"`
	AppliedRate              *decimal.Decimal           `json:"applied_rate,omitempty"`
	ProviderRateTimestamp    *time.Time                 `json:"provider_rate_timestamp,omitempty"`
	Status                   models.ConversionStatus    `json:"status"`
	FailureReason            string                     `json:"failure_reason,omitempty"`
}

// ConversionFilter defines filtering and pagination for querying Conversions.
type ConversionFilter struct {
	CreatorID       string                   `json:"creator_id"`
	DomainContextID string                   `json:"domain_context_id"`
	Status          *models.ConversionStatus `json:"status"`
	SourceID        string                   `json:"source_id"`
	DestinationID   string                   `json:"destination_id"`
	Page            int                      `json:"page"`
	Size            int                      `json:"size"`
}

// TrialFilter defines filtering and pagination for querying provider trials.
type TrialFilter struct {
	ProviderCode string `json:"provider_code"`
	ConversionID string `json:"conversion_id"`
	Page         int    `json:"page"`
	Size         int    `json:"size"`
}
