package employee

import "github.com/google/uuid"

type Role string

const (
	RoleStaff   Role = "staff"
	RoleManager Role = "manager"
	RoleAdmin   Role = "admin"
)

type Employee struct {
	ID       uuid.UUID
	Username string
	Email    string
	FullName string
	Role     Role
	IsActive bool
}
