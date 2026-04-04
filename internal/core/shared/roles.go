package shared

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type Actor struct {
	UserID string
	Role   Role
}
