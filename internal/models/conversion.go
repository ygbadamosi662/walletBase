package models

import (
	"encoding/json"
	"time"

	"github.com/shopspring/decimal"
)

// ConversionValueKind distinguishes recognised materialistic ValueUnits from user CustomValues.
type ConversionValueKind string

const (
	ConversionValueKindValueUnit   ConversionValueKind = "value_unit"
	ConversionValueKindCustomValue ConversionValueKind = "custom_value"
)

// IsValid returns true when the value kind is recognised.
func (k ConversionValueKind) IsValid() bool {
	return k == ConversionValueKindValueUnit || k == ConversionValueKindCustomValue
}

// ConversionStatus represents the immutable outcome of a Conversion.
type ConversionStatus string

const (
	ConversionStatusSucceeded ConversionStatus = "succeeded"
	ConversionStatusFailed    ConversionStatus = "failed"
)

// TrialOutcome represents the immutable outcome of a single provider trial.
type TrialOutcome string

const (
	TrialOutcomeSucceeded TrialOutcome = "succeeded"
	TrialOutcomeFailed    TrialOutcome = "failed"
)

// ConversionProvider represents a platform-managed external conversion rate provider.
type ConversionProvider struct {
	ID                 string    `json:"id"`
	Code               string    `json:"code"`
	Name               string    `json:"name"`
	Supported          bool      `json:"supported"`
	MaxRateAgeSeconds  int64     `json:"max_rate_age_seconds"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// ConversionProviderTrial is an immutable audit record of a single provider rate attempt.
type ConversionProviderTrial struct {
	ID                    string           `json:"id"`
	ConversionID          string           `json:"conversion_id"`
	ProviderCode          string           `json:"provider_code"`
	PreferenceOrder       int              `json:"preference_order"`
	Outcome               TrialOutcome     `json:"outcome"`
	FailureReason         string           `json:"failure_reason,omitempty"`
	ReturnedRate          *decimal.Decimal `json:"returned_rate,omitempty"`
	ProviderRateTimestamp *time.Time       `json:"provider_rate_timestamp,omitempty"`
	ResponseMetadata      json.RawMessage  `json:"response_metadata,omitempty"`
	TrialTimestamp        time.Time        `json:"trial_timestamp"`
}

// Conversion is an immutable first-class record establishing equivalence between two value units.
type Conversion struct {
	ID                       string                    `json:"id"`
	CreatorID                string                    `json:"creator_id"`
	SourceType               ConversionValueKind       `json:"source_type"`
	SourceID                 string                    `json:"source_id"`
	SourceCode               string                    `json:"source_code"`
	SourceAmount             decimal.Decimal           `json:"source_amount"`
	DestinationType          ConversionValueKind       `json:"destination_type"`
	DestinationID            string                    `json:"destination_id"`
	DestinationCode          string                    `json:"destination_code"`
	DestinationAmount        *decimal.Decimal          `json:"destination_amount,omitempty"`
	SourceBackingValueUnitID string                    `json:"source_backing_value_unit_id,omitempty"`
	SourceBackingAmount      *decimal.Decimal          `json:"source_backing_amount,omitempty"`
	DestBackingValueUnitID   string                    `json:"dest_backing_value_unit_id,omitempty"`
	DestBackingAmount        *decimal.Decimal          `json:"dest_backing_amount,omitempty"`
	DomainContextID          *string                   `json:"domain_context_id,omitempty"`
	CapturedPreferences      []string                  `json:"captured_preferences"`
	ProviderUsed             string                    `json:"provider_used,omitempty"`
	AppliedRate              *decimal.Decimal          `json:"applied_rate,omitempty"`
	ProviderRateTimestamp    *time.Time                `json:"provider_rate_timestamp,omitempty"`
	Status                   ConversionStatus          `json:"status"`
	FailureReason            string                    `json:"failure_reason,omitempty"`
	Trials                   []ConversionProviderTrial `json:"trials,omitempty"`
	CreatedAt                time.Time                 `json:"created_at"`
}

// ProviderPerformance summarizes historical reliability derived from immutable trial records.
type ProviderPerformance struct {
	ProviderCode    string     `json:"provider_code"`
	TotalTrials     int64      `json:"total_trials"`
	SucceededTrials int64      `json:"succeeded_trials"`
	FailedTrials    int64      `json:"failed_trials"`
	SuccessRate     float64    `json:"success_rate"`
	LastTrialAt     *time.Time `json:"last_trial_at,omitempty"`
}
