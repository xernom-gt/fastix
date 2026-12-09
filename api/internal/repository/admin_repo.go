package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"fastix/api/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AdminRepository defines persistence for Admin HQ authentication, KYB review, escrow, payouts, leads, and venues.
type AdminRepository interface {
	FindAdminByEmail(ctx context.Context, email string) (domain.AdminRecord, error)
	ListKYBSubmissions(ctx context.Context, statusFilter string) ([]domain.AdminKYBItemDTO, error)
	GetKYBMetaByID(ctx context.Context, legalityID string) (string, error)
	DecideKYBTx(ctx context.Context, legalityID, adminID, decision, reason, venueCode, defaultCity, defaultLokasi, defaultPinHash string, defaultLat, defaultLng float64) (domain.AdminKYBItemDTO, error)
	GetAdminEscrowSummary(ctx context.Context) (domain.AdminEscrowSummaryDTO, error)
	UpdatePayoutStatusTx(ctx context.Context, payoutID, status, gatewayRef string) (domain.AdminPayoutDTO, error)
	ListPartnerLeads(ctx context.Context) ([]domain.AdminPartnerLeadDTO, error)
	ListAdminVenues(ctx context.Context) ([]domain.AdminVenueSummaryDTO, error)
	SetVenuePublished(ctx context.Context, venueID string, isPublished bool) (domain.AdminVenueSummaryDTO, error)
}

// PgxAdminRepository implements AdminRepository using pgxpool.
type PgxAdminRepository struct {
	pool *pgxpool.Pool
}

// NewPgxAdminRepository creates a PostgreSQL-backed AdminRepository.
func NewPgxAdminRepository(pool *pgxpool.Pool) *PgxAdminRepository {
	return &PgxAdminRepository{pool: pool}
}

func (r *PgxAdminRepository) FindAdminByEmail(ctx context.Context, email string) (domain.AdminRecord, error) {
	var rec domain.AdminRecord
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, email, password_hash, full_name, is_active
		FROM admins
		WHERE LOWER(email) = LOWER($1)
	`, email).Scan(&rec.ID, &rec.Email, &rec.PasswordHash, &rec.FullName, &rec.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AdminRecord{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AdminRecord{}, fmt.Errorf("find admin by email: %w", err)
	}
	return rec, nil
}

func (r *PgxAdminRepository) ListKYBSubmissions(ctx context.Context, statusFilter string) ([]domain.AdminKYBItemDTO, error) {
	baseQuery := `
		SELECT
			ol.id::text,
			ol.user_id::text,
			u.full_name,
			COALESCE(u.email, ''),
			u.phone_number,
			ol.venue_name,
			ol.kota_kode,
			ol.venue_address,
			ol.ktp_number,
			ol.ktp_photo_url,
			ol.npwp_number,
			ol.npwp_photo_url,
			COALESCE(ol.nib_number, ''),
			ol.bank_code,
			ol.bank_account_number,
			ol.bank_account_name,
			ol.verification_status::text,
			ol.rejection_reason,
			v.venue_code,
			ol.verified_at,
			ol.updated_at
		FROM owner_legalities ol
		JOIN users u ON u.id = ol.user_id
		LEFT JOIN LATERAL (
			SELECT venue_code
			FROM venues
			WHERE owner_id = u.id
			ORDER BY created_at ASC
			LIMIT 1
		) v ON TRUE
	`

	var (
		rows pgx.Rows
		err  error
	)
	if statusFilter != "" && statusFilter != "ALL" {
		rows, err = r.pool.Query(ctx, baseQuery+` WHERE ol.verification_status::text = $1 ORDER BY ol.updated_at DESC`, statusFilter)
	} else {
		rows, err = r.pool.Query(ctx, baseQuery+` ORDER BY ol.updated_at DESC`)
	}
	if err != nil {
		return nil, fmt.Errorf("list kyb submissions: %w", err)
	}
	defer rows.Close()

	wib := time.FixedZone("WIB", 7*3600)
	items := make([]domain.AdminKYBItemDTO, 0)
	for rows.Next() {
		item, scanErr := scanAdminKYBItem(rows, wib)
		if scanErr != nil {
			return nil, fmt.Errorf("scan kyb submission: %w", scanErr)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate kyb submissions: %w", err)
	}
	return items, nil
}

func (r *PgxAdminRepository) GetKYBMetaByID(ctx context.Context, legalityID string) (string, error) {
	var kotaKode string
	err := r.pool.QueryRow(ctx, `
		SELECT kota_kode
		FROM owner_legalities
		WHERE id = $1::uuid
	`, legalityID).Scan(&kotaKode)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get kyb meta by id: %w", err)
	}
	return kotaKode, nil
}

func (r *PgxAdminRepository) DecideKYBTx(
	ctx context.Context,
	legalityID, adminID, decision, reason, venueCode, defaultCity, defaultLokasi, defaultPinHash string,
	defaultLat, defaultLng float64,
) (domain.AdminKYBItemDTO, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.AdminKYBItemDTO{}, fmt.Errorf("begin decide kyb tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		userID       string
		venueName    string
		kotaKode     string
		venueAddress string
	)
	err = tx.QueryRow(ctx, `
		SELECT user_id::text, venue_name, kota_kode, venue_address
		FROM owner_legalities
		WHERE id = $1::uuid
		FOR UPDATE
	`, legalityID).Scan(&userID, &venueName, &kotaKode, &venueAddress)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AdminKYBItemDTO{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AdminKYBItemDTO{}, fmt.Errorf("lock owner legality: %w", err)
	}

	if decision == "APPROVED" {
		if _, err := tx.Exec(ctx, `
			UPDATE owner_legalities
			SET
				verification_status = 'APPROVED',
				rejection_reason = NULL,
				verified_by_admin_id = $2::uuid,
				verified_at = NOW(),
				updated_at = NOW()
			WHERE id = $1::uuid
		`, legalityID, adminID); err != nil {
			return domain.AdminKYBItemDTO{}, fmt.Errorf("approve owner legality: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			UPDATE users
			SET role = 'MITRA', is_verified = TRUE, updated_at = NOW()
			WHERE id = $1::uuid
		`, userID); err != nil {
			return domain.AdminKYBItemDTO{}, fmt.Errorf("promote user to mitra: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO owner_balances (owner_id)
			VALUES ($1::uuid)
			ON CONFLICT (owner_id) DO NOTHING
		`, userID); err != nil {
			return domain.AdminKYBItemDTO{}, fmt.Errorf("ensure owner balance: %w", err)
		}

		var existingVenues int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*)::int FROM venues WHERE owner_id = $1::uuid`, userID).Scan(&existingVenues); err != nil {
			return domain.AdminKYBItemDTO{}, fmt.Errorf("count owner venues: %w", err)
		}

		if existingVenues == 0 {
			finalVenueName := strings.TrimSpace(venueName)
			if finalVenueName == "" {
				finalVenueName = "Destinasi Wisata Mitra"
			}
			finalKotaKode := strings.ToLower(strings.TrimSpace(kotaKode))
			if finalKotaKode == "" {
				finalKotaKode = "bali"
			}
			finalAddress := strings.TrimSpace(venueAddress)
			if finalAddress == "" {
				finalAddress = "Indonesia"
			}

			var newVenueID string
			if err := tx.QueryRow(ctx, `
				INSERT INTO venues (
					owner_id, legality_id, venue_code, name, kota_kode, city, lokasi, address,
					latitude, longitude, kategori, harga_mulai, is_published, approved_at
				)
				VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, 'alam_geopark', 50000, TRUE, NOW())
				RETURNING id::text
			`, userID, legalityID, venueCode, finalVenueName, finalKotaKode, defaultCity, defaultLokasi, finalAddress, defaultLat, defaultLng).Scan(&newVenueID); err != nil {
				return domain.AdminKYBItemDTO{}, fmt.Errorf("insert default mitra venue: %w", err)
			}

			if _, err := tx.Exec(ctx, `
				INSERT INTO tickets (venue_id, title, description, price, daily_quota, is_active)
				VALUES ($1::uuid, 'Tiket Masuk Reguler', 'Tiket masuk reguler destinasi wisata', 50000, 200, TRUE)
			`, newVenueID); err != nil {
				return domain.AdminKYBItemDTO{}, fmt.Errorf("insert default venue ticket: %w", err)
			}

			if _, err := tx.Exec(ctx, `
				INSERT INTO staffs (venue_id, staff_name, pin_hash, is_active)
				VALUES ($1::uuid, 'Staf Gate Utama', $2, TRUE)
			`, newVenueID, defaultPinHash); err != nil {
				return domain.AdminKYBItemDTO{}, fmt.Errorf("insert default venue staff: %w", err)
			}
		}
	} else {
		if _, err := tx.Exec(ctx, `
			UPDATE owner_legalities
			SET
				verification_status = 'REJECTED',
				rejection_reason = $3,
				verified_by_admin_id = $2::uuid,
				verified_at = NOW(),
				updated_at = NOW()
			WHERE id = $1::uuid
		`, legalityID, adminID, reason); err != nil {
			return domain.AdminKYBItemDTO{}, fmt.Errorf("reject owner legality: %w", err)
		}
	}

	wib := time.FixedZone("WIB", 7*3600)
	row := tx.QueryRow(ctx, `
		SELECT
			ol.id::text,
			ol.user_id::text,
			u.full_name,
			COALESCE(u.email, ''),
			u.phone_number,
			ol.venue_name,
			ol.kota_kode,
			ol.venue_address,
			ol.ktp_number,
			ol.ktp_photo_url,
			ol.npwp_number,
			ol.npwp_photo_url,
			COALESCE(ol.nib_number, ''),
			ol.bank_code,
			ol.bank_account_number,
			ol.bank_account_name,
			ol.verification_status::text,
			ol.rejection_reason,
			v.venue_code,
			ol.verified_at,
			ol.updated_at
		FROM owner_legalities ol
		JOIN users u ON u.id = ol.user_id
		LEFT JOIN LATERAL (
			SELECT venue_code
			FROM venues
			WHERE owner_id = u.id
			ORDER BY created_at ASC
			LIMIT 1
		) v ON TRUE
		WHERE ol.id = $1::uuid
	`, legalityID)

	updated, err := scanAdminKYBItem(row, wib)
	if err != nil {
		return domain.AdminKYBItemDTO{}, fmt.Errorf("fetch updated kyb item: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.AdminKYBItemDTO{}, fmt.Errorf("commit decide kyb tx: %w", err)
	}
	return updated, nil
}

func scanAdminKYBItem(row venueRowScanner, wib *time.Location) (domain.AdminKYBItemDTO, error) {
	var (
		item       domain.AdminKYBItemDTO
		verifiedAt *time.Time
		updatedAt  time.Time
	)
	if err := row.Scan(
		&item.ID,
		&item.UserID,
		&item.ApplicantName,
		&item.ApplicantEmail,
		&item.ApplicantPhone,
		&item.VenueName,
		&item.KotaKode,
		&item.VenueAddress,
		&item.RawKTP,
		&item.KTPPhotoURL,
		&item.RawNPWP,
		&item.NPWPPhotoURL,
		&item.NIBNumber,
		&item.BankCode,
		&item.BankAccountNumber,
		&item.BankAccountName,
		&item.VerificationStatus,
		&item.RejectionReason,
		&item.VenueCode,
		&verifiedAt,
		&updatedAt,
	); err != nil {
		return domain.AdminKYBItemDTO{}, err
	}
	if verifiedAt != nil {
		formatted := verifiedAt.In(wib).Format(time.RFC3339)
		item.VerifiedAt = &formatted
	}
	item.UpdatedAt = updatedAt.In(wib).Format(time.RFC3339)
	return item, nil
}

func (r *PgxAdminRepository) GetAdminEscrowSummary(ctx context.Context) (domain.AdminEscrowSummaryDTO, error) {
	summary := domain.AdminEscrowSummaryDTO{
		Payouts:         []domain.AdminPayoutDTO{},
		RecentMutations: []domain.AdminMutationDTO{},
	}

	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(total_amount)::bigint, 0), COALESCE(SUM(platform_fee)::bigint, 0)
		FROM transactions
		WHERE payment_status = 'PAID'
	`).Scan(&summary.TotalGrossRevenue, &summary.TotalPlatformFee); err != nil {
		return summary, fmt.Errorf("query total platform revenue: %w", err)
	}

	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(
			CASE WHEN (SELECT COUNT(*) FROM redemptions r_all WHERE r_all.transaction_item_id = ti.id) = 1
				THEN ti.unit_price * ti.quantity
				ELSE ti.unit_price
			END
		), 0)::bigint
		FROM redemptions r
		JOIN transaction_items ti ON ti.id = r.transaction_item_id
		JOIN transactions tr ON tr.id = ti.transaction_id
		WHERE tr.payment_status = 'PAID' AND r.status = 'VALID'
	`).Scan(&summary.TotalHoldingPlatform); err != nil {
		return summary, fmt.Errorf("query total holding platform: %w", err)
	}

	if err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(pending_balance)::bigint, 0), COALESCE(SUM(available_balance)::bigint, 0)
		FROM owner_balances
	`).Scan(&summary.TotalPendingBalance, &summary.TotalAvailableBalance); err != nil {
		return summary, fmt.Errorf("query total owner balances: %w", err)
	}

	wib := time.FixedZone("WIB", 7*3600)

	pRows, err := r.pool.Query(ctx, `
		SELECT
			p.id::text, p.owner_id::text, u.full_name,
			p.amount::bigint, p.admin_fee::bigint,
			p.bank_code, p.bank_account_number, p.bank_account_name,
			p.status::text, p.gateway_disbursement_id, p.created_at, p.transferred_at
		FROM payouts p
		JOIN users u ON u.id = p.owner_id
		ORDER BY p.created_at DESC
		LIMIT 50
	`)
	if err != nil {
		return summary, fmt.Errorf("query admin payouts: %w", err)
	}
	for pRows.Next() {
		var (
			p             domain.AdminPayoutDTO
			createdAt     time.Time
			transferredAt *time.Time
		)
		if err := pRows.Scan(
			&p.ID, &p.OwnerID, &p.OwnerName,
			&p.Amount, &p.AdminFee,
			&p.BankCode, &p.BankAccountNumber, &p.BankAccountName,
			&p.Status, &p.GatewayDisbursementID, &createdAt, &transferredAt,
		); err != nil {
			pRows.Close()
			return summary, fmt.Errorf("scan admin payout: %w", err)
		}
		p.NetAmount = p.Amount - p.AdminFee
		p.CreatedAt = createdAt.In(wib).Format(time.RFC3339)
		if transferredAt != nil {
			formatted := transferredAt.In(wib).Format(time.RFC3339)
			p.TransferredAt = &formatted
		}
		summary.Payouts = append(summary.Payouts, p)
	}
	if err := pRows.Err(); err != nil {
		pRows.Close()
		return summary, fmt.Errorf("iterate admin payouts: %w", err)
	}
	pRows.Close()

	mRows, err := r.pool.Query(ctx, `
		SELECT bm.id::text, bm.owner_id::text, u.full_name, bm.amount::bigint, bm.type::text, bm.description, bm.created_at
		FROM balance_mutations bm
		JOIN users u ON u.id = bm.owner_id
		ORDER BY bm.created_at DESC
		LIMIT 50
	`)
	if err != nil {
		return summary, fmt.Errorf("query admin mutations: %w", err)
	}
	for mRows.Next() {
		var (
			m         domain.AdminMutationDTO
			createdAt time.Time
		)
		if err := mRows.Scan(&m.ID, &m.OwnerID, &m.OwnerName, &m.Amount, &m.Type, &m.Description, &createdAt); err != nil {
			mRows.Close()
			return summary, fmt.Errorf("scan admin mutation: %w", err)
		}
		m.CreatedAt = createdAt.In(wib).Format(time.RFC3339)
		summary.RecentMutations = append(summary.RecentMutations, m)
	}
	if err := mRows.Err(); err != nil {
		mRows.Close()
		return summary, fmt.Errorf("iterate admin mutations: %w", err)
	}
	mRows.Close()

	return summary, nil
}

func (r *PgxAdminRepository) UpdatePayoutStatusTx(ctx context.Context, payoutID, status, gatewayRef string) (domain.AdminPayoutDTO, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.AdminPayoutDTO{}, fmt.Errorf("begin update payout status tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var (
		ownerID       string
		amount        int64
		currentStatus string
	)
	err = tx.QueryRow(ctx, `
		SELECT owner_id::text, amount::bigint, status::text
		FROM payouts
		WHERE id = $1::uuid
		FOR UPDATE
	`, payoutID).Scan(&ownerID, &amount, &currentStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AdminPayoutDTO{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AdminPayoutDTO{}, fmt.Errorf("lock payout row: %w", err)
	}

	if currentStatus == "SUCCESS" || currentStatus == "FAILED" {
		return domain.AdminPayoutDTO{}, domain.NewAppError(domain.ErrConflict, "PAYOUT_ALREADY_FINAL", "Status pencairan dana sudah final dan tidak dapat diubah.", nil)
	}

	var gatewayArg *string
	if trimmed := strings.TrimSpace(gatewayRef); trimmed != "" {
		gatewayArg = &trimmed
	}

	if _, err := tx.Exec(ctx, `
		UPDATE payouts
		SET
			status = $2::payout_status,
			gateway_disbursement_id = COALESCE($3, gateway_disbursement_id),
			transferred_at = CASE WHEN $2 = 'SUCCESS' THEN NOW() ELSE transferred_at END
		WHERE id = $1::uuid
	`, payoutID, status, gatewayArg); err != nil {
		return domain.AdminPayoutDTO{}, fmt.Errorf("update payout status: %w", err)
	}

	if status == "FAILED" {
		if _, err := tx.Exec(ctx, `
			UPDATE owner_balances
			SET available_balance = available_balance + $2, updated_at = NOW()
			WHERE owner_id = $1::uuid
		`, ownerID, amount); err != nil {
			return domain.AdminPayoutDTO{}, fmt.Errorf("refund owner available balance: %w", err)
		}

		if _, err := tx.Exec(ctx, `
			INSERT INTO balance_mutations (owner_id, amount, type, reference_type, reference_id, description)
			VALUES ($1::uuid, $2, 'PAYOUT_REFUND', 'PAYOUT', $3::uuid, 'Pengembalian dana payout gagal')
		`, ownerID, amount, payoutID); err != nil {
			return domain.AdminPayoutDTO{}, fmt.Errorf("insert payout refund mutation: %w", err)
		}
	}

	wib := time.FixedZone("WIB", 7*3600)
	var (
		res           domain.AdminPayoutDTO
		createdAt     time.Time
		transferredAt *time.Time
	)
	if err := tx.QueryRow(ctx, `
		SELECT
			p.id::text, p.owner_id::text, u.full_name,
			p.amount::bigint, p.admin_fee::bigint,
			p.bank_code, p.bank_account_number, p.bank_account_name,
			p.status::text, p.gateway_disbursement_id, p.created_at, p.transferred_at
		FROM payouts p
		JOIN users u ON u.id = p.owner_id
		WHERE p.id = $1::uuid
	`, payoutID).Scan(
		&res.ID, &res.OwnerID, &res.OwnerName,
		&res.Amount, &res.AdminFee,
		&res.BankCode, &res.BankAccountNumber, &res.BankAccountName,
		&res.Status, &res.GatewayDisbursementID, &createdAt, &transferredAt,
	); err != nil {
		return domain.AdminPayoutDTO{}, fmt.Errorf("fetch updated payout: %w", err)
	}
	res.NetAmount = res.Amount - res.AdminFee
	res.CreatedAt = createdAt.In(wib).Format(time.RFC3339)
	if transferredAt != nil {
		formatted := transferredAt.In(wib).Format(time.RFC3339)
		res.TransferredAt = &formatted
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.AdminPayoutDTO{}, fmt.Errorf("commit update payout status tx: %w", err)
	}
	return res, nil
}

func (r *PgxAdminRepository) ListPartnerLeads(ctx context.Context) ([]domain.AdminPartnerLeadDTO, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, venue_name, kota_kode, pic_name, whatsapp, email, status::text, created_at
		FROM partner_leads
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list partner leads: %w", err)
	}
	defer rows.Close()

	wib := time.FixedZone("WIB", 7*3600)
	leads := make([]domain.AdminPartnerLeadDTO, 0)
	for rows.Next() {
		var (
			l         domain.AdminPartnerLeadDTO
			createdAt time.Time
		)
		if err := rows.Scan(&l.ID, &l.VenueName, &l.KotaKode, &l.PicName, &l.Whatsapp, &l.Email, &l.Status, &createdAt); err != nil {
			return nil, fmt.Errorf("scan partner lead: %w", err)
		}
		l.CreatedAt = createdAt.In(wib).Format(time.RFC3339)
		leads = append(leads, l)
	}
	return leads, rows.Err()
}

func (r *PgxAdminRepository) ListAdminVenues(ctx context.Context) ([]domain.AdminVenueSummaryDTO, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT v.id::text, v.venue_code, v.name, v.kota_kode, v.lokasi, u.full_name, v.is_published, v.created_at
		FROM venues v
		JOIN users u ON u.id = v.owner_id
		ORDER BY v.created_at DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("list admin venues: %w", err)
	}
	defer rows.Close()

	wib := time.FixedZone("WIB", 7*3600)
	venues := make([]domain.AdminVenueSummaryDTO, 0)
	for rows.Next() {
		var (
			v         domain.AdminVenueSummaryDTO
			createdAt time.Time
		)
		if err := rows.Scan(&v.ID, &v.VenueCode, &v.Nama, &v.KotaKode, &v.Lokasi, &v.OwnerName, &v.IsPublished, &createdAt); err != nil {
			return nil, fmt.Errorf("scan admin venue: %w", err)
		}
		v.CreatedAt = createdAt.In(wib).Format(time.RFC3339)
		venues = append(venues, v)
	}
	return venues, rows.Err()
}

func (r *PgxAdminRepository) SetVenuePublished(ctx context.Context, venueID string, isPublished bool) (domain.AdminVenueSummaryDTO, error) {
	var (
		v         domain.AdminVenueSummaryDTO
		createdAt time.Time
	)
	err := r.pool.QueryRow(ctx, `
		UPDATE venues v
		SET is_published = $2, updated_at = NOW()
		FROM users u
		WHERE v.id = $1::uuid AND u.id = v.owner_id
		RETURNING v.id::text, v.venue_code, v.name, v.kota_kode, v.lokasi, u.full_name, v.is_published, v.created_at
	`, venueID, isPublished).Scan(
		&v.ID, &v.VenueCode, &v.Nama, &v.KotaKode, &v.Lokasi, &v.OwnerName, &v.IsPublished, &createdAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AdminVenueSummaryDTO{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.AdminVenueSummaryDTO{}, fmt.Errorf("set venue published: %w", err)
	}
	v.CreatedAt = createdAt.In(time.FixedZone("WIB", 7*3600)).Format(time.RFC3339)
	return v, nil
}
