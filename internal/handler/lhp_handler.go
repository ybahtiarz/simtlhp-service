package handler

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ybahtiarz/simtlhp-service/internal/domain"
)

type Meta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	TotalPages int `json:"total_pages"`
}

type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
}

type Handler struct {
	service  domain.LHPService
	validate *validator.Validate
}

func NewLHPHandler(service domain.LHPService) *Handler {
	return &Handler{service: service, validate: validator.New()}
}

func (h *Handler) RegisterRoutes(r fiber.Router) {
	r.Post("/lhp", h.Create)
	r.Get("/lhp", h.List)
	r.Get("/lhp/:id", h.Detail)
	r.Patch("/lhp/:id", h.Update)
	r.Delete("/lhp/:id", h.Delete)
}

func (h *Handler) Create(c fiber.Ctx) error {
	var req domain.CreateLHPRequest
	if err := c.Bind().Body(&req); err != nil {
		return writeError(c, fmt.Errorf("bind create: %w: %w", domain.ErrInvalidInput, err))
	}
	if err := h.validate.Struct(req); err != nil {
		return writeError(c, fmt.Errorf("validasi create: %w: %w", domain.ErrInvalidInput, err))
	}

	data, err := h.service.CreateLHP(c.Context(), req)
	if err != nil {
		return writeError(c, err)
	}
	return writeSuccess(c, fiber.StatusCreated, "data berhasil dibuat", data, nil)
}

func (h *Handler) Detail(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, err)
	}

	data, err := h.service.GetLHPDetail(c.Context(), id)
	if err != nil {
		return writeError(c, err)
	}
	return writeSuccess(c, fiber.StatusOK, "data berhasil diambil", data, nil)
}

func (h *Handler) List(c fiber.Ctx) error {
	var f domain.LHPFilter

	if err := c.Bind().Query(&f); err != nil {
		return writeError(c, fmt.Errorf("bind query: %w: %w", domain.ErrInvalidInput, err))
	}

	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 10
	}

	if err := ValidasiTanggalFilter(f); err != nil {
		return writeError(c, err)
	}

	data, totalPages, err := h.service.ListLHP(c.Context(), f)
	if err != nil {
		return writeError(c, err)
	}

	return writeSuccess(c, fiber.StatusOK, "data berhasil diambil", data, &Meta{
		Page:       f.Page,
		PerPage:    f.Limit,
		TotalPages: int(totalPages),
	})
}

func (h *Handler) Update(c fiber.Ctx) error {
	var req domain.UpdateLHPRequest

	id, err := parseID(c)
	if err != nil {
		return writeError(c, err)
	}

	if err := c.Bind().Body(&req); err != nil {
		return writeError(c, fmt.Errorf("bind update: %w: %w", domain.ErrInvalidInput, err))
	}

	if err := h.validate.Struct(req); err != nil {
		return writeError(c, fmt.Errorf("validasi update: %w: %w", domain.ErrInvalidInput, err))
	}

	data, err := h.service.UpdateLHP(c.Context(), id, req)
	if err != nil {
		return writeError(c, err)
	}

	return writeSuccess(c, fiber.StatusOK, "data berhasil diperbarui", data, nil)
}

func (h *Handler) Delete(c fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return writeError(c, err)
	}

	if err := h.service.DeleteLHP(c.Context(), id); err != nil {
		return writeError(c, err)
	}

	return writeSuccess(c, fiber.StatusOK, "data berhasil dihapus", nil, nil)
}

func parseID(c fiber.Ctx) (uint64, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, domain.ErrInvalidInput
	}
	return id, nil
}

func writeError(c fiber.Ctx, err error) error {
	status, message := fiber.StatusInternalServerError, "terjadi kesalahan pada server"
	log.Printf("lhp: %v", err)
	switch {
	case errors.Is(err, domain.ErrLHPNotFound):
		status, message = fiber.StatusNotFound, "LHP tidak ditemukan"
	case errors.Is(err, domain.ErrInvalidInput):
		status, message = fiber.StatusBadRequest, "data yang dikirim tidak valid"
	}

	return c.Status(status).JSON(fiber.Map{
		"success": false,
		"message": message,
	})
}

func writeSuccess(c fiber.Ctx, status int, message string, data any, meta *Meta) error {
	return c.Status(status).JSON(&APIResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}

func ValidasiTanggalFilter(f domain.LHPFilter) error {
	var start, end time.Time
	var err error

	if f.StartDate != nil {
		if start, err = time.Parse(domain.LayoutTanggal, *f.StartDate); err != nil {
			return fmt.Errorf("start_date harus berformat YYYY-MM-DD: %w", domain.ErrInvalidInput)
		}
	}
	if f.EndDate != nil {
		if end, err = time.Parse(domain.LayoutTanggal, *f.EndDate); err != nil {
			return fmt.Errorf("end_date harus berformat YYYY-MM-DD: %w", domain.ErrInvalidInput)
		}
	}
	if f.StartDate != nil && f.EndDate != nil && start.After(end) {
		return fmt.Errorf("start_date tidak boleh setelah end_date: %w", domain.ErrInvalidInput)
	}
	return nil
}
