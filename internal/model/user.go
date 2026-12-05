package model

import (
	"time"
)

type User struct {
	ID              string     `db:"id"`
	Email           string     `db:"email"`
	PasswordHash    *string    `db:"password_hash"` // Nullable for passwordless users
	EmailVerifiedAt *time.Time `db:"email_verified_at"`
	Name            string     `db:"name"`
	// Role is NULL for customer accounts. Staff accounts always have one.
	Role                       *string    `db:"role"`
	WhatsAppNumber             *string    `db:"whatsapp_number"`
	TemporaryPasswordExpiresAt *time.Time `db:"temporary_password_expires_at"`
	CreatedAt                  time.Time  `db:"created_at"`
	UpdatedAt                  time.Time  `db:"updated_at"`

	// Computed fields (not in database)
	AvatarURL   string `db:"-"`
	PasswordSet bool   `db:"-"`
}

func (u *User) HasPassword() bool {
	return u.PasswordSet || (u.PasswordHash != nil && *u.PasswordHash != "")
}

// Staff reports whether the account has one of the managed staff roles.
func (u *User) Staff() bool {
	return u != nil && u.Role != nil && StaffRole(*u.Role)
}

// HasRole reports whether the account has exactly role.
func (u *User) HasRole(role string) bool {
	return u != nil && u.Role != nil && *u.Role == role
}

// MustChangePassword reports whether the account holds a manager-issued
// temporary password. An expired credential still marks the account.
func (u *User) MustChangePassword() bool {
	return u != nil && u.TemporaryPasswordExpiresAt != nil
}
