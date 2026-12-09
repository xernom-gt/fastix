package service

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"fastix/api/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type stubAdminRepo struct {
	admin        domain.AdminRecord
	findAdminErr error
	kybItems     []domain.AdminKYBItemDTO
	kybKotaKode  string
	decideCalled bool
	decideArgs   struct {
		legalityID string
		adminID    string
		decision   string
		reason     string
		venueCode  string
		city       string
		lokasi     string
		pinHash    string
		lat        float64
		lng        float64
	}
	payoutUpdatedStatus string
	payoutGatewayRef    string
}

func (r *stubAdminRepo) FindAdminByEmail(_ context.Context, email string) (domain.AdminRecord, error) {
	if r.findAdminErr != nil {
		return domain.AdminRecord{}, r.findAdminErr
	}
	if strings.EqualFold(r.admin.Email, email) {
		return r.admin, nil
	}
	return domain.AdminRecord{}, domain.ErrNotFound
}

func (r *stubAdminRepo) ListKYBSubmissions(_ context.Context, _ string) ([]domain.AdminKYBItemDTO, error) {
	out := make([]domain.AdminKYBItemDTO, len(r.kybItems))
	copy(out, r.kybItems)
	return out, nil
}

func (r *stubAdminRepo) GetKYBMetaByID(_ context.Context, _ string) (string, error) {
	return r.kybKotaKode, nil
}

func (r *stubAdminRepo) DecideKYBTx(
	_ context.Context,
	legalityID, adminID, decision, reason, venueCode, defaultCity, defaultLokasi, defaultPinHash string,
	defaultLat, defaultLng float64,
) (domain.AdminKYBItemDTO, error) {
	r.decideCalled = true
	r.decideArgs.legalityID = legalityID
	r.decideArgs.adminID = adminID
	r.decideArgs.decision = decision
	r.decideArgs.reason = reason
	r.decideArgs.venueCode = venueCode
	r.decideArgs.city = defaultCity
	r.decideArgs.lokasi = defaultLokasi
	r.decideArgs.pinHash = defaultPinHash
	r.decideArgs.lat = defaultLat
	r.decideArgs.lng = defaultLng

	var vc *string
	if decision == "APPROVED" {
		vc = &venueCode
	}
	var rej *string
	if decision == "REJECTED" {
		rej = &reason
	}
	return domain.AdminKYBItemDTO{
		ID:                 legalityID,
		VerificationStatus: decision,
		RejectionReason:    rej,
		VenueCode:          vc,
		RawKTP:             "3404011508950001",
		RawNPWP:            "092542943407000",
	}, nil
}

func (r *stubAdminRepo) GetAdminEscrowSummary(_ context.Context) (domain.AdminEscrowSummaryDTO, error) {
	return domain.AdminEscrowSummaryDTO{}, nil
}

func (r *stubAdminRepo) UpdatePayoutStatusTx(_ context.Context, payoutID, status, gatewayRef string) (domain.AdminPayoutDTO, error) {
	r.payoutUpdatedStatus = status
	r.payoutGatewayRef = gatewayRef
	var gw *string
	if gatewayRef != "" {
		gw = &gatewayRef
	}
	return domain.AdminPayoutDTO{
		ID:                    payoutID,
		Status:                status,
		GatewayDisbursementID: gw,
	}, nil
}

func (r *stubAdminRepo) ListPartnerLeads(_ context.Context) ([]domain.AdminPartnerLeadDTO, error) {
	return []domain.AdminPartnerLeadDTO{}, nil
}

func (r *stubAdminRepo) ListAdminVenues(_ context.Context) ([]domain.AdminVenueSummaryDTO, error) {
	return []domain.AdminVenueSummaryDTO{}, nil
}

func (r *stubAdminRepo) SetVenuePublished(_ context.Context, venueID string, isPublished bool) (domain.AdminVenueSummaryDTO, error) {
	return domain.AdminVenueSummaryDTO{ID: venueID, IsPublished: isPublished}, nil
}

func TestAdminLogin(t *testing.T) {
	const jwtSecret = "admin-test-jwt-secret"
	hash, err := bcrypt.GenerateFromPassword([]byte("fastixadmin123"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	repo := &stubAdminRepo{
		admin: domain.AdminRecord{
			ID:           "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa",
			Email:        "admin@fastix.id",
			PasswordHash: string(hash),
			FullName:     "Admin HQ Fastix",
			IsActive:     true,
		},
	}
	svc := NewAdminService(repo, jwtSecret, make([]byte, 32))
	ctx := context.Background()

	t.Run("valid credentials issue ADMIN_HQ JWT", func(t *testing.T) {
		res, err := svc.Login(ctx, domain.AdminLoginRequest{
			Email:    "ADMIN@fastix.id",
			Password: "fastixadmin123",
		})
		if err != nil {
			t.Fatalf("Login failed: %v", err)
		}
		if res.AccessToken == "" {
			t.Fatal("expected non-empty accessToken")
		}
		if res.Admin.Role != domain.RoleAdminHQ {
			t.Fatalf("expected role %q, got %q", domain.RoleAdminHQ, res.Admin.Role)
		}

		var claims domain.AuthClaims
		parsed, err := jwt.ParseWithClaims(res.AccessToken, &claims, func(_ *jwt.Token) (any, error) {
			return []byte(jwtSecret), nil
		})
		if err != nil || !parsed.Valid {
			t.Fatalf("invalid JWT: %v", err)
		}
		if claims.SubjectID != repo.admin.ID || claims.Role != domain.RoleAdminHQ {
			t.Fatalf("unexpected JWT claims: %+v", claims)
		}
	})

	t.Run("wrong password returns ErrUnauthorized", func(t *testing.T) {
		_, err := svc.Login(ctx, domain.AdminLoginRequest{
			Email:    "admin@fastix.id",
			Password: "wrongpassword",
		})
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized, got %v", err)
		}
	})

	t.Run("inactive admin returns ErrUnauthorized", func(t *testing.T) {
		inactiveRepo := &stubAdminRepo{
			admin: domain.AdminRecord{
				ID:           repo.admin.ID,
				Email:        repo.admin.Email,
				PasswordHash: repo.admin.PasswordHash,
				FullName:     repo.admin.FullName,
				IsActive:     false,
			},
		}
		inactiveSvc := NewAdminService(inactiveRepo, jwtSecret, make([]byte, 32))
		_, err := inactiveSvc.Login(ctx, domain.AdminLoginRequest{
			Email:    "admin@fastix.id",
			Password: "fastixadmin123",
		})
		if !errors.Is(err, domain.ErrUnauthorized) {
			t.Fatalf("expected ErrUnauthorized for inactive admin, got %v", err)
		}
	})
}

func TestAdminListKYBMasking(t *testing.T) {
	key, err := hex.DecodeString("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("decode key: %v", err)
	}

	encKTP, err := EncryptAES256GCM(key, "3404011508950001")
	if err != nil {
		t.Fatalf("encrypt ktp: %v", err)
	}
	encNPWP, err := EncryptAES256GCM(key, "092542943407000")
	if err != nil {
		t.Fatalf("encrypt npwp: %v", err)
	}

	repo := &stubAdminRepo{
		kybItems: []domain.AdminKYBItemDTO{
			{
				ID:                 "11111111-1111-1111-1111-111111111111",
				RawKTP:             encKTP,
				RawNPWP:            encNPWP,
				VerificationStatus: "PENDING",
			},
			{
				ID:                 "22222222-2222-2222-2222-222222222222",
				RawKTP:             "DEMO-KTP-1234",
				RawNPWP:            "12345678",
				VerificationStatus: "APPROVED",
			},
		},
	}

	svc := NewAdminService(repo, "jwt-secret", key)
	items, err := svc.ListKYB(context.Background(), "ALL")
	if err != nil {
		t.Fatalf("ListKYB failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].KTPMasked != "3404********0001" {
		t.Fatalf("expected masked KTP 3404********0001, got %q", items[0].KTPMasked)
	}
	if items[0].NPWPMasked != "0925*******7000" {
		t.Fatalf("expected masked NPWP 0925*******7000, got %q", items[0].NPWPMasked)
	}
	if items[1].KTPMasked != "DEMO*****1234" {
		t.Fatalf("expected fallback masked KTP DEMO*****1234, got %q", items[1].KTPMasked)
	}
	if items[1].NPWPMasked != "12****78" {
		t.Fatalf("expected masked 8-char NPWP 12****78, got %q", items[1].NPWPMasked)
	}
}

func TestAdminDecideKYB(t *testing.T) {
	const (
		legalityID = "11111111-1111-1111-1111-111111111111"
		adminID    = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	)
	ctx := context.Background()

	t.Run("REJECTED without reason fails validation", func(t *testing.T) {
		repo := &stubAdminRepo{}
		svc := NewAdminService(repo, "jwt-secret", make([]byte, 32))

		_, err := svc.DecideKYB(ctx, legalityID, adminID, domain.AdminKYBDecisionRequest{
			Decision: "REJECTED",
			Reason:   "   ",
		})
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
		if repo.decideCalled {
			t.Fatal("expected DecideKYBTx not to be called when reason is empty")
		}
	})

	t.Run("APPROVED succeeds with LOKA-XXXX venueCode and region meta", func(t *testing.T) {
		repo := &stubAdminRepo{kybKotaKode: "jogja"}
		svc := NewAdminService(repo, "jwt-secret", make([]byte, 32))

		res, err := svc.DecideKYB(ctx, legalityID, adminID, domain.AdminKYBDecisionRequest{
			Decision: "approved",
		})
		if err != nil {
			t.Fatalf("DecideKYB APPROVED failed: %v", err)
		}
		if !repo.decideCalled {
			t.Fatal("expected DecideKYBTx to be called")
		}
		if res.VerificationStatus != "APPROVED" || res.VenueCode == nil || !strings.HasPrefix(*res.VenueCode, "LOKA-") {
			t.Fatalf("unexpected approved KYB response: %+v", res)
		}
		if repo.decideArgs.city != "D.I. Yogyakarta" {
			t.Fatalf("expected resolved city D.I. Yogyakarta, got %q", repo.decideArgs.city)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(repo.decideArgs.pinHash), []byte("123456")); err != nil {
			t.Fatalf("expected default staff PIN hash for 123456: %v", err)
		}
	})
}

func TestAdminUpdatePayoutStatus(t *testing.T) {
	const payoutID = "33333333-3333-3333-3333-333333333333"
	ctx := context.Background()

	t.Run("invalid payout UUID fails validation", func(t *testing.T) {
		svc := NewAdminService(&stubAdminRepo{}, "jwt-secret", make([]byte, 32))
		_, err := svc.UpdatePayoutStatus(ctx, "bad-uuid", domain.AdminUpdatePayoutStatusRequest{Status: "SUCCESS"})
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("invalid status fails validation", func(t *testing.T) {
		svc := NewAdminService(&stubAdminRepo{}, "jwt-secret", make([]byte, 32))
		_, err := svc.UpdatePayoutStatus(ctx, payoutID, domain.AdminUpdatePayoutStatusRequest{Status: "PENDING"})
		if !errors.Is(err, domain.ErrValidation) {
			t.Fatalf("expected ErrValidation, got %v", err)
		}
	})

	t.Run("valid status SUCCESS updates payout with gateway ref", func(t *testing.T) {
		repo := &stubAdminRepo{}
		svc := NewAdminService(repo, "jwt-secret", make([]byte, 32))

		res, err := svc.UpdatePayoutStatus(ctx, payoutID, domain.AdminUpdatePayoutStatusRequest{
			Status:                "success",
			GatewayDisbursementID: "DISB-001",
		})
		if err != nil {
			t.Fatalf("UpdatePayoutStatus failed: %v", err)
		}
		if res.Status != "SUCCESS" || res.GatewayDisbursementID == nil || *res.GatewayDisbursementID != "DISB-001" {
			t.Fatalf("unexpected payout response: %+v", res)
		}
	})
}
