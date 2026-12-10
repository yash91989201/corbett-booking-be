package api

import (
	"net/http"

	"github.com/yash91989201/corbett-booking-be/internal/ctxkeys"
	"github.com/yash91989201/corbett-booking-be/internal/model"
	"github.com/yash91989201/corbett-booking-be/internal/service"
)

// CatalogHandler serves the admin-managed stay and room catalog.
type CatalogHandler struct {
	catalog *service.CatalogService
}

func NewCatalogHandler(catalog *service.CatalogService) *CatalogHandler {
	return &CatalogHandler{catalog}
}

type catalogListResponse struct {
	Items []model.Stay `json:"items"`
}

type catalogNameRequest struct {
	Name string `json:"name"`
}

func (h *CatalogHandler) List(w http.ResponseWriter, r *http.Request) {
	stays, err := h.catalog.List(ctxkeys.User(r.Context()))
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, catalogListResponse{Items: stays})
}

func (h *CatalogHandler) CreateStay(w http.ResponseWriter, r *http.Request) {
	var v catalogNameRequest
	if !Decode(w, r, &v) {
		return
	}
	stay, err := h.catalog.CreateStay(ctxkeys.User(r.Context()), v.Name)
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusCreated, struct {
		Stay *model.Stay `json:"stay"`
	}{stay})
}

func (h *CatalogHandler) RenameStay(w http.ResponseWriter, r *http.Request) {
	var v catalogNameRequest
	if !Decode(w, r, &v) {
		return
	}
	stay, err := h.catalog.RenameStay(ctxkeys.User(r.Context()), r.PathValue("id"), v.Name)
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, struct {
		Stay *model.Stay `json:"stay"`
	}{stay})
}

func (h *CatalogHandler) ArchiveStay(w http.ResponseWriter, r *http.Request) {
	if err := h.catalog.ArchiveStay(ctxkeys.User(r.Context()), r.PathValue("id")); err != nil {
		ServiceError(w, err)
		return
	}
	NoContent(w)
}

func (h *CatalogHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var v catalogNameRequest
	if !Decode(w, r, &v) {
		return
	}
	room, err := h.catalog.CreateRoom(ctxkeys.User(r.Context()), r.PathValue("id"), v.Name)
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusCreated, struct {
		Room *model.Room `json:"room"`
	}{room})
}

func (h *CatalogHandler) RenameRoom(w http.ResponseWriter, r *http.Request) {
	var v catalogNameRequest
	if !Decode(w, r, &v) {
		return
	}
	room, err := h.catalog.RenameRoom(
		ctxkeys.User(r.Context()), r.PathValue("id"), r.PathValue("roomId"), v.Name)
	if err != nil {
		ServiceError(w, err)
		return
	}
	JSON(w, http.StatusOK, struct {
		Room *model.Room `json:"room"`
	}{room})
}

func (h *CatalogHandler) ArchiveRoom(w http.ResponseWriter, r *http.Request) {
	err := h.catalog.ArchiveRoom(ctxkeys.User(r.Context()), r.PathValue("id"), r.PathValue("roomId"))
	if err != nil {
		ServiceError(w, err)
		return
	}
	NoContent(w)
}
