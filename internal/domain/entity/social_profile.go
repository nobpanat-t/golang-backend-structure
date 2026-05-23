package entity

type SocialProfile struct {
	ID           string `json:"id"`
	ProviderName string `json:"provider_name"`
	Email        string `json:"email"`
	Name         string `json:"name"`
	Picture      string `json:"picture"`
}
