package profile

import "github.com/google/uuid"

type UpdateProfileRequest struct {
	FullName  string `json:"full_name"`
	Address   string `json:"address"`
	NINNumber string `json:"nin_number"`
	BVN       string `json:"bvn"`
}

type ProfileResponse struct {
	ID                uuid.UUID        `json:"id"`
	UserID            uuid.UUID        `json:"user_id"`
	FullName          string           `json:"full_name"`
	Address           string           `json:"address"`
	HasNIN            bool             `json:"has_nin"`
	HasBVN            bool             `json:"has_bvn"`
	ProofOfAddressURL string           `json:"proof_of_address_url,omitempty"`
	IDCardURL         string           `json:"id_card_url,omitempty"`
	Tier              VerificationTier `json:"tier"`
}
