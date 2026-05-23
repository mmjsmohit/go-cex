package models

type User struct {
	ID       string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"-"`
}
