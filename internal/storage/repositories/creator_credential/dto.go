package creator_credential

// SaveCreatorCredentialDTO carries fields for creating a CreatorCredential.
type SaveCreatorCredentialDTO struct {
	ID        string `json:"id"`
	CreatorID string `json:"creator_id"`
	Name      string `json:"name"`
	KeyPrefix string `json:"key_prefix"`
	KeyHash   string `json:"key_hash"`
}

// CreatorCredentialFilter defines filtering and pagination for listing credentials.
type CreatorCredentialFilter struct {
	CreatorID string `json:"creator_id"`
	Page      int    `json:"page"`
	Size      int    `json:"size"`
}
