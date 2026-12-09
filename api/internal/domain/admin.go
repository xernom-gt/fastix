package domain

// AdminRecord holds persisted admin HQ credentials.
type AdminRecord struct {
	ID           string
	Email        string
	PasswordHash string
	FullName     string
	IsActive     bool
}

// AdminProfile represents the authenticated admin HQ user.
type AdminProfile struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Role     string `json:"role"`
}

// AdminLoginRequest is the input for POST /api/v1/admin/auth/login.
type AdminLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AdminAuthResponse is returned upon successful admin HQ login.
type AdminAuthResponse struct {
	AccessToken string       `json:"accessToken"`
	Admin       AdminProfile `json:"admin"`
}

// AdminKYBItemDTO represents a mitra KYB submission for admin review.
type AdminKYBItemDTO struct {
	ID                 string  `json:"id"`
	UserID             string  `json:"userId"`
	ApplicantName      string  `json:"applicantName"`
	ApplicantEmail     string  `json:"applicantEmail"`
	ApplicantPhone     string  `json:"applicantPhone"`
	VenueName          string  `json:"venueName"`
	KotaKode           string  `json:"kotaKode"`
	VenueAddress       string  `json:"venueAddress"`
	RawKTP             string  `json:"-"`
	KTPMasked          string  `json:"ktpMasked"`
	KTPPhotoURL        string  `json:"ktpPhotoUrl"`
	RawNPWP            string  `json:"-"`
	NPWPMasked         string  `json:"npwpMasked"`
	NPWPPhotoURL       string  `json:"npwpPhotoUrl"`
	NIBNumber          string  `json:"nibNumber"`
	BankCode           string  `json:"bankCode"`
	BankAccountNumber  string  `json:"bankAccountNumber"`
	BankAccountName    string  `json:"bankAccountName"`
	VerificationStatus string  `json:"verificationStatus"`
	RejectionReason    *string `json:"rejectionReason,omitempty"`
	VenueCode          *string `json:"venueCode,omitempty"`
	VerifiedAt         *string `json:"verifiedAt,omitempty"`
	UpdatedAt          string  `json:"updatedAt"`
}

// AdminKYBDecisionRequest is the input for PATCH /api/v1/admin/kyb/:id/decision.
type AdminKYBDecisionRequest struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// AdminPayoutDTO represents a mitra payout request for admin disbursement management.
type AdminPayoutDTO struct {
	ID                    string  `json:"id"`
	OwnerID               string  `json:"ownerId"`
	OwnerName             string  `json:"ownerName"`
	Amount                int64   `json:"amount"`
	AdminFee              int64   `json:"adminFee"`
	NetAmount             int64   `json:"netAmount"`
	BankCode              string  `json:"bankCode"`
	BankAccountNumber     string  `json:"bankAccountNumber"`
	BankAccountName       string  `json:"bankAccountName"`
	Status                string  `json:"status"`
	GatewayDisbursementID *string `json:"gatewayDisbursementId,omitempty"`
	CreatedAt             string  `json:"createdAt"`
	TransferredAt         *string `json:"transferredAt,omitempty"`
}

// AdminMutationDTO represents a balance mutation entry across all mitra owners.
type AdminMutationDTO struct {
	ID          string `json:"id"`
	OwnerID     string `json:"ownerId"`
	OwnerName   string `json:"ownerName"`
	Amount      int64  `json:"amount"`
	Type        string `json:"type"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}

// AdminEscrowSummaryDTO aggregates platform-wide escrow, revenue, payouts, and mutations.
type AdminEscrowSummaryDTO struct {
	TotalGrossRevenue     int64              `json:"totalGrossRevenue"`
	TotalPlatformFee      int64              `json:"totalPlatformFee"`
	TotalHoldingPlatform  int64              `json:"totalHoldingPlatform"`
	TotalPendingBalance   int64              `json:"totalPendingBalance"`
	TotalAvailableBalance int64              `json:"totalAvailableBalance"`
	Payouts               []AdminPayoutDTO   `json:"payouts"`
	RecentMutations       []AdminMutationDTO `json:"recentMutations"`
}

// AdminUpdatePayoutStatusRequest is the input for PATCH /api/v1/admin/payouts/:id/status.
type AdminUpdatePayoutStatusRequest struct {
	Status                string `json:"status"`
	GatewayDisbursementID string `json:"gatewayDisbursementId"`
}

// AdminPartnerLeadDTO represents a partner inquiry submitted from the landing page.
type AdminPartnerLeadDTO struct {
	ID        string `json:"id"`
	VenueName string `json:"venueName"`
	KotaKode  string `json:"kotaKode"`
	PicName   string `json:"picName"`
	Whatsapp  string `json:"whatsapp"`
	Email     string `json:"email"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

// AdminVenueSummaryDTO represents a venue summary in the admin catalog overview.
type AdminVenueSummaryDTO struct {
	ID          string `json:"id"`
	VenueCode   string `json:"venueCode"`
	Nama        string `json:"nama"`
	KotaKode    string `json:"kotaKode"`
	Lokasi      string `json:"lokasi"`
	OwnerName   string `json:"ownerName"`
	IsPublished bool   `json:"isPublished"`
	CreatedAt   string `json:"createdAt"`
}

// AdminPublishVenueRequest is the input for PATCH /api/v1/admin/venues/:id/publish.
type AdminPublishVenueRequest struct {
	IsPublished bool `json:"isPublished"`
}
