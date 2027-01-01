package models

import (
	"net/url"
	"strings"
)

// ReferenceType identifies the predefined category of an artifact referenced by an accounting record.
type ReferenceType string

const (
	ReferenceTypeLocalizedIntegration     ReferenceType = "localized-integration"
	ReferenceTypeCoordinationCost         ReferenceType = "coordination-cost"
	ReferenceTypeDomainServiceConsumption ReferenceType = "domain-service-consumption"
	ReferenceTypeVECSOSProducedOutcome    ReferenceType = "vec-os-produced-outcome"
	ReferenceTypeMedia                    ReferenceType = "media"
	ReferenceTypeBarter                   ReferenceType = "barter"
)

// IsValid returns true when the ReferenceType is one of the predefined supported types.
func (t ReferenceType) IsValid() bool {
	switch t {
	case ReferenceTypeLocalizedIntegration,
		ReferenceTypeCoordinationCost,
		ReferenceTypeDomainServiceConsumption,
		ReferenceTypeVECSOSProducedOutcome,
		ReferenceTypeMedia,
		ReferenceTypeBarter:
		return true
	default:
		return false
	}
}

// TypedReference is a reusable, first-class reference identifying an artifact
// associated with an accounting record (Position or Usage).
type TypedReference struct {
	Type        ReferenceType `json:"type"`
	ReferenceID string        `json:"reference_id"`
	URL         string        `json:"url,omitempty"`
}

// Normalize trims whitespace from all reference fields.
func (r TypedReference) Normalize() TypedReference {
	return TypedReference{
		Type:        ReferenceType(strings.TrimSpace(strings.ToLower(string(r.Type)))),
		ReferenceID: strings.TrimSpace(r.ReferenceID),
		URL:         strings.TrimSpace(r.URL),
	}
}

// Validate checks that Type is a predefined ReferenceType, ReferenceID is non-empty,
// and any optional URL is a well-formed HTTP/HTTPS URL.
func (r TypedReference) Validate(fieldPrefix string) *ValidationErrors {
	n := r.Normalize()
	verrs := &ValidationErrors{}
	if !n.Type.IsValid() {
		verrs.Add(fieldPrefix+".type", "invalid", "reference type must be a predefined supported type")
	}
	if n.ReferenceID == "" {
		verrs.Add(fieldPrefix+".reference_id", "required", "reference_id is required")
	}
	if n.URL != "" {
		parsed, err := url.ParseRequestURI(n.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			verrs.Add(fieldPrefix+".url", "invalid", "url must be a valid http or https URL")
		}
	}
	if verrs.HasErrors() {
		return verrs
	}
	return nil
}
