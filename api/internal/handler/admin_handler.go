package handler

import (
	"fastix/api/internal/domain"
	"fastix/api/internal/middleware"
	"fastix/api/internal/response"
	"fastix/api/internal/service"

	"github.com/gofiber/fiber/v2"
)

// AdminHandler exposes Admin HQ endpoints for login, KYB review, escrow, payouts, leads, and venues.
type AdminHandler struct {
	svc *service.AdminService
}

// NewAdminHandler constructs an AdminHandler.
func NewAdminHandler(svc *service.AdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

func (h *AdminHandler) Login(c *fiber.Ctx) error {
	var req domain.AdminLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid.", nil)
	}

	res, err := h.svc.Login(c.UserContext(), req)
	if err != nil {
		return handleDomainError(c, err)
	}
	return response.OK(c, res, nil)
}

func (h *AdminHandler) ListKYB(c *fiber.Ctx) error {
	items, err := h.svc.ListKYB(c.UserContext(), c.Query("status"))
	if err != nil {
		return handleDomainError(c, err)
	}
	total := len(items)
	return response.OK(c, items, &response.Meta{Total: &total})
}

func (h *AdminHandler) DecideKYB(c *fiber.Ctx) error {
	claims, ok := middleware.GetAuthClaims(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "Autentikasi diperlukan.", nil)
	}

	var req domain.AdminKYBDecisionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid.", nil)
	}

	res, err := h.svc.DecideKYB(c.UserContext(), c.Params("id"), claims.SubjectID, req)
	if err != nil {
		return handleDomainError(c, err)
	}
	return response.OK(c, res, nil)
}

func (h *AdminHandler) GetEscrowSummary(c *fiber.Ctx) error {
	summary, err := h.svc.GetEscrowSummary(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	return response.OK(c, summary, nil)
}

func (h *AdminHandler) UpdatePayoutStatus(c *fiber.Ctx) error {
	var req domain.AdminUpdatePayoutStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid.", nil)
	}

	payout, err := h.svc.UpdatePayoutStatus(c.UserContext(), c.Params("id"), req)
	if err != nil {
		return handleDomainError(c, err)
	}
	return response.OK(c, payout, nil)
}

func (h *AdminHandler) ListPartnerLeads(c *fiber.Ctx) error {
	leads, err := h.svc.ListPartnerLeads(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	total := len(leads)
	return response.OK(c, leads, &response.Meta{Total: &total})
}

func (h *AdminHandler) ListVenues(c *fiber.Ctx) error {
	venues, err := h.svc.ListVenues(c.UserContext())
	if err != nil {
		return handleDomainError(c, err)
	}
	total := len(venues)
	return response.OK(c, venues, &response.Meta{Total: &total})
}

func (h *AdminHandler) UpdateVenuePublish(c *fiber.Ctx) error {
	var req domain.AdminPublishVenueRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid.", nil)
	}

	venue, err := h.svc.SetVenuePublished(c.UserContext(), c.Params("id"), req)
	if err != nil {
		return handleDomainError(c, err)
	}
	return response.OK(c, venue, nil)
}
