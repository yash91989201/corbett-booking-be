package model

import "time"

const (
	RoleSuperAdmin = "super_admin"
	RoleAdmin      = "admin"
	RoleAgent      = "agent"

	TemporaryPasswordLifetime = 24 * time.Hour
	RestrictedSessionLifetime = 15 * time.Minute
)

// StaffRole reports whether role names one of the managed staff roles.
func StaffRole(role string) bool {
	return role == RoleSuperAdmin || role == RoleAdmin || role == RoleAgent
}
