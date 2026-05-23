package entity

type ResidentEntityBase struct {
	UID         string `json:"uid" db:"uid"`
	DisplayName string `json:"display_name" db:"display_name"`
}
