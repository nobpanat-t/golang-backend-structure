package entity

type UserProfile struct {
	Uid          string  `json:"uid" db:"uid"`
	Email        string  `json:"email" db:"email"`
	Password     *string `json:"password,omitempty" db:"password" `
	DisplayName  string  `json:"display_name" db:"display_name"`
	UserTypeName string  `json:"user_type_name" db:"user_type_name"`
}
