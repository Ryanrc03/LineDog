package models

type Character string

const (
	CharXiaobai   Character = "xiaobai"
	CharXiaojimao Character = "xiaojimao"
)

func ValidCharacter(c Character) bool {
	switch c {
	case CharXiaobai, CharXiaojimao:
		return true
	}
	return false
}

type PetStatus string

const (
	StatusSleeping PetStatus = "sleeping"
	StatusWorking  PetStatus = "working"
	StatusEating   PetStatus = "eating"
	StatusWalking  PetStatus = "walking"
)

func ValidStatus(s PetStatus) bool {
	switch s {
	case StatusSleeping, StatusWorking, StatusEating, StatusWalking:
		return true
	}
	return false
}

type User struct {
	ID        string    `json:"id"`
	Nickname  string    `json:"nickname"`
	Character Character `json:"character"`
}

type Pair struct {
	Code    string `json:"code"`
	UserAID string `json:"user_a_id"`
	UserBID string `json:"user_b_id,omitempty"`
}

type PartnerStatusUpdatedMessage struct {
	Type             string    `json:"type"`
	PartnerCharacter Character `json:"partner_character"`
	PartnerStatus    PetStatus `json:"partner_status"`
}
