package api

import (
	"net/http"
	"time"

	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

// StaffHandler serves role-scoped staff account management. Each method
// closes over the target role fixed by its route.
type StaffHandler struct {
	accounts *service.AccountService
}

func NewStaffHandler(accounts *service.AccountService) *StaffHandler {
	return &StaffHandler{accounts: accounts}
}

// StaffAccount is the account shape returned by staff management routes.
type StaffAccount struct {
	ID                 string  `json:"id"`
	Email              string  `json:"email"`
	Name               string  `json:"name"`
	Role               string  `json:"role"`
	WhatsAppNumber     *string `json:"whatsapp_number"`
	MustChangePassword bool    `json:"must_change_password"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
}

func NewStaffAccount(user *model.User) StaffAccount {
	role := ""
	if user.Role != nil {
		role = *user.Role
	}
	return StaffAccount{
		ID:                 user.ID,
		Email:              user.Email,
		Name:               user.Name,
		Role:               role,
		WhatsAppNumber:     user.WhatsAppNumber,
		MustChangePassword: user.MustChangePassword(),
		CreatedAt:          user.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:          user.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

type StaffListResponse struct {
	Items []StaffAccount `json:"items"`
}

type StaffAccountResponse struct {
	Account StaffAccount `json:"account"`
}

type createStaffRequest struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Password       string `json:"password"`
	WhatsAppNumber string `json:"whatsapp_number"`
}

type updateStaffRequest struct {
	Name           *string `json:"name"`
	WhatsAppNumber *string `json:"whatsapp_number"`
	Email          *string `json:"email"`
	Password       *string `json:"password"`
}

type temporaryPasswordRequest struct {
	Password string `json:"password"`
}

// cookieStaff returns the signed-in staff account, rejecting bearer
// credentials. It writes the answer and returns nil when the request cannot
// continue.
func (h *StaffHandler) cookieStaff(w http.ResponseWriter, r *http.Request) *model.User {
	user := ctxkeys.User(r.Context())
	if user == nil {
		Error(w, http.StatusUnauthorized, "unauthenticated", "Sign in to continue.")
		return nil
	}
	if !user.Staff() {
		Error(w, http.StatusForbidden, "forbidden", "Staff account access is required.")
		return nil
	}
	return user
}

func (h *StaffHandler) List(role string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := h.cookieStaff(w, r)
		if user == nil {
			return
		}
		accounts, err := h.accounts.List(user, role)
		if err != nil {
			ServiceError(w, err)
			return
		}
		items := make([]StaffAccount, 0, len(accounts))
		for index := range accounts {
			items = append(items, NewStaffAccount(&accounts[index]))
		}
		JSON(w, http.StatusOK, StaffListResponse{Items: items})
	}
}

func (h *StaffHandler) Get(role string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := h.cookieStaff(w, r)
		if user == nil {
			return
		}
		account, err := h.accounts.Get(user, role, r.PathValue("id"))
		if err != nil {
			ServiceError(w, err)
			return
		}
		JSON(w, http.StatusOK, StaffAccountResponse{Account: NewStaffAccount(account)})
	}
}

func (h *StaffHandler) Create(role string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := h.cookieStaff(w, r)
		if user == nil {
			return
		}
		var request createStaffRequest
		if !Decode(w, r, &request) {
			return
		}
		account, err := h.accounts.Create(user, role, service.CreateAccountInput{
			Name:           request.Name,
			Email:          request.Email,
			Password:       request.Password,
			WhatsAppNumber: request.WhatsAppNumber,
		})
		if err != nil {
			ServiceError(w, err)
			return
		}
		JSON(w, http.StatusCreated, StaffAccountResponse{Account: NewStaffAccount(account)})
	}
}

func (h *StaffHandler) Update(role string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := h.cookieStaff(w, r)
		if user == nil {
			return
		}
		var request updateStaffRequest
		if !Decode(w, r, &request) {
			return
		}
		account, err := h.accounts.Update(user, role, r.PathValue("id"), service.UpdateAccountInput{
			Name:           request.Name,
			WhatsAppNumber: request.WhatsAppNumber,
			Email:          request.Email,
			Password:       request.Password,
		})
		if err != nil {
			ServiceError(w, err)
			return
		}
		JSON(w, http.StatusOK, StaffAccountResponse{Account: NewStaffAccount(account)})
	}
}

func (h *StaffHandler) IssueTemporaryPassword(role string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := h.cookieStaff(w, r)
		if user == nil {
			return
		}
		var request temporaryPasswordRequest
		if !Decode(w, r, &request) {
			return
		}
		if err := h.accounts.IssueTemporaryPassword(user, role, r.PathValue("id"), request.Password); err != nil {
			ServiceError(w, err)
			return
		}
		NoContent(w)
	}
}

func (h *StaffHandler) Delete(role string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := h.cookieStaff(w, r)
		if user == nil {
			return
		}
		if err := h.accounts.Delete(user, role, r.PathValue("id")); err != nil {
			ServiceError(w, err)
			return
		}
		NoContent(w)
	}
}
