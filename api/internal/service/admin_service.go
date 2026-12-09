package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"fastix/api/internal/domain"
	"fastix/api/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

// AdminService handles Admin HQ authentication, KYB review, escrow monitoring, payouts, leads, and venue publishing.
type AdminService struct {
	repo      repository.AdminRepository
	jwtSecret string
	kybAESKey []byte
}

// NewAdminService constructs an AdminService.
func NewAdminService(repo repository.AdminRepository, jwtSecret string, kybAESKey []byte) *AdminService {
	return &AdminService{
		repo:      repo,
		jwtSecret: jwtSecret,
		kybAESKey: kybAESKey,
	}
}

// Login authenticates an Admin HQ account and returns a signed ADMIN_HQ JWT.
func (s *AdminService) Login(ctx context.Context, req domain.AdminLoginRequest) (domain.AdminAuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || len(req.Password) < minPassword {
		return domain.AdminAuthResponse{}, domain.NewAppError(domain.ErrValidation, "VALIDATION_ERROR", "Email dan kata sandi minimal 6 karakter wajib diisi.", nil)
	}

	admin, err := s.repo.FindAdminByEmail(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.AdminAuthResponse{}, domain.NewAppError(domain.ErrUnauthorized, "INVALID_CREDENTIALS", "Email atau kata sandi admin salah.", nil)
	}
	if err != nil {
		return domain.AdminAuthResponse{}, err
	}

	if !admin.IsActive {
		return domain.AdminAuthResponse{}, domain.NewAppError(domain.ErrUnauthorized, "ADMIN_INACTIVE", "Akun admin tidak aktif.", nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		return domain.AdminAuthResponse{}, domain.NewAppError(domain.ErrUnauthorized, "INVALID_CREDENTIALS", "Email atau kata sandi admin salah.", nil)
	}

	token, err := issueJWT(s.jwtSecret, admin.ID, domain.RoleAdminHQ, "", "")
	if err != nil {
		return domain.AdminAuthResponse{}, err
	}

	return domain.AdminAuthResponse{
		AccessToken: token,
		Admin: domain.AdminProfile{
			ID:       admin.ID,
			Email:    admin.Email,
			FullName: admin.FullName,
			Role:     domain.RoleAdminHQ,
		},
	}, nil
}

// ListKYB returns KYB submissions with decrypted & masked KTP/NPWP numbers.
func (s *AdminService) ListKYB(ctx context.Context, statusFilter string) ([]domain.AdminKYBItemDTO, error) {
	status := strings.ToUpper(strings.TrimSpace(statusFilter))
	switch status {
	case "", "ALL", "NOT_SUBMITTED", "PENDING", "APPROVED", "REJECTED":
	default:
		return nil, domain.NewAppError(domain.ErrValidation, "INVALID_STATUS_FILTER", "Filter status KYB tidak valid.", nil)
	}

	items, err := s.repo.ListKYBSubmissions(ctx, status)
	if err != nil {
		return nil, err
	}
	for i := range items {
		s.populateMaskedKYB(&items[i])
	}
	return items, nil
}

// DecideKYB approves or rejects a mitra KYB submission.
func (s *AdminService) DecideKYB(ctx context.Context, legalityID, adminID string, req domain.AdminKYBDecisionRequest) (domain.AdminKYBItemDTO, error) {
	if !isValidUUID(legalityID) {
		return domain.AdminKYBItemDTO{}, domain.NewAppError(domain.ErrValidation, "INVALID_KYB_ID", "Format ID pengajuan KYB harus berupa UUID yang valid.", nil)
	}

	decision := strings.ToUpper(strings.TrimSpace(req.Decision))
	if decision != "APPROVED" && decision != "REJECTED" {
		return domain.AdminKYBItemDTO{}, domain.NewAppError(domain.ErrValidation, "INVALID_DECISION", "Keputusan harus APPROVED atau REJECTED.", nil)
	}

	reason := strings.TrimSpace(req.Reason)
	if decision == "REJECTED" && reason == "" {
		return domain.AdminKYBItemDTO{}, domain.NewAppError(domain.ErrValidation, "REJECTION_REASON_REQUIRED", "Alasan penolakan wajib diisi saat menolak KYB.", nil)
	}

	var (
		venueCode      string
		defaultCity    string
		defaultLokasi  string
		defaultPinHash string
		defaultLat     float64
		defaultLng     float64
	)

	if decision == "APPROVED" {
		kotaKode, err := s.repo.GetKYBMetaByID(ctx, legalityID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.AdminKYBItemDTO{}, domain.NewAppError(domain.ErrNotFound, "KYB_NOT_FOUND", "Data pengajuan KYB tidak ditemukan.", nil)
		}
		if err != nil {
			return domain.AdminKYBItemDTO{}, err
		}

		kotaKode = strings.ToLower(strings.TrimSpace(kotaKode))
		if kotaKode == "" {
			kotaKode = "bali"
		}
		city, lokasi, center, ok := resolveRegionMeta(kotaKode)
		if !ok {
			city = kotaKode
			lokasi = kotaKode
			center = domain.GeoPoint{Lat: -7.7956, Lng: 110.3695}
		}
		defaultCity = city
		defaultLokasi = lokasi
		defaultLat = center.Lat
		defaultLng = center.Lng

		suffix, err := randomHexUpper(2)
		if err != nil {
			return domain.AdminKYBItemDTO{}, fmt.Errorf("generate venue code: %w", err)
		}
		venueCode = "LOKA-" + suffix

		pinHash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcryptCost)
		if err != nil {
			return domain.AdminKYBItemDTO{}, fmt.Errorf("hash default staff pin: %w", err)
		}
		defaultPinHash = string(pinHash)
	}

	updated, err := s.repo.DecideKYBTx(ctx, legalityID, adminID, decision, reason, venueCode, defaultCity, defaultLokasi, defaultPinHash, defaultLat, defaultLng)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.AdminKYBItemDTO{}, domain.NewAppError(domain.ErrNotFound, "KYB_NOT_FOUND", "Data pengajuan KYB tidak ditemukan.", nil)
	}
	if err != nil {
		return domain.AdminKYBItemDTO{}, err
	}

	s.populateMaskedKYB(&updated)
	return updated, nil
}

// GetEscrowSummary returns platform-wide escrow, revenue, payouts, and recent mutations.
func (s *AdminService) GetEscrowSummary(ctx context.Context) (domain.AdminEscrowSummaryDTO, error) {
	return s.repo.GetAdminEscrowSummary(ctx)
}

// UpdatePayoutStatus updates a mitra payout status (PROCESSING, SUCCESS, FAILED) and refunds on FAILED.
func (s *AdminService) UpdatePayoutStatus(ctx context.Context, payoutID string, req domain.AdminUpdatePayoutStatusRequest) (domain.AdminPayoutDTO, error) {
	if !isValidUUID(payoutID) {
		return domain.AdminPayoutDTO{}, domain.NewAppError(domain.ErrValidation, "INVALID_PAYOUT_ID", "Format payoutId harus berupa UUID yang valid.", nil)
	}

	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status != "PROCESSING" && status != "SUCCESS" && status != "FAILED" {
		return domain.AdminPayoutDTO{}, domain.NewAppError(domain.ErrValidation, "INVALID_PAYOUT_STATUS", "Status payout harus PROCESSING, SUCCESS, atau FAILED.", nil)
	}

	payout, err := s.repo.UpdatePayoutStatusTx(ctx, payoutID, status, strings.TrimSpace(req.GatewayDisbursementID))
	if errors.Is(err, domain.ErrNotFound) {
		return domain.AdminPayoutDTO{}, domain.NewAppError(domain.ErrNotFound, "PAYOUT_NOT_FOUND", "Permintaan pencairan dana tidak ditemukan.", nil)
	}
	return payout, err
}

// ListPartnerLeads returns partner inquiries ordered newest first.
func (s *AdminService) ListPartnerLeads(ctx context.Context) ([]domain.AdminPartnerLeadDTO, error) {
	return s.repo.ListPartnerLeads(ctx)
}

// ListVenues returns all venues for admin catalog oversight.
func (s *AdminService) ListVenues(ctx context.Context) ([]domain.AdminVenueSummaryDTO, error) {
	return s.repo.ListAdminVenues(ctx)
}

// SetVenuePublished toggles a venue's published status.
func (s *AdminService) SetVenuePublished(ctx context.Context, venueID string, req domain.AdminPublishVenueRequest) (domain.AdminVenueSummaryDTO, error) {
	if !isValidUUID(venueID) {
		return domain.AdminVenueSummaryDTO{}, domain.NewAppError(domain.ErrValidation, "INVALID_VENUE_ID", "Format venueId harus berupa UUID yang valid.", nil)
	}

	venue, err := s.repo.SetVenuePublished(ctx, venueID, req.IsPublished)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.AdminVenueSummaryDTO{}, domain.NewAppError(domain.ErrNotFound, "VENUE_NOT_FOUND", "Destinasi tidak ditemukan.", nil)
	}
	return venue, err
}

func (s *AdminService) populateMaskedKYB(item *domain.AdminKYBItemDTO) {
	ktpPlain := item.RawKTP
	if len(s.kybAESKey) == 32 && item.RawKTP != "" {
		if dec, err := DecryptAES256GCM(s.kybAESKey, item.RawKTP); err == nil {
			ktpPlain = dec
		}
	}
	npwpPlain := item.RawNPWP
	if len(s.kybAESKey) == 32 && item.RawNPWP != "" {
		if dec, err := DecryptAES256GCM(s.kybAESKey, item.RawNPWP); err == nil {
			npwpPlain = dec
		}
	}
	item.KTPMasked = maskSecretNumber(ktpPlain)
	item.NPWPMasked = maskSecretNumber(npwpPlain)
}

func maskSecretNumber(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	n := len(trimmed)
	if n <= 4 {
		return strings.Repeat("*", n)
	}
	if n <= 8 {
		return trimmed[:2] + strings.Repeat("*", n-4) + trimmed[n-2:]
	}
	return trimmed[:4] + strings.Repeat("*", n-8) + trimmed[n-4:]
}
