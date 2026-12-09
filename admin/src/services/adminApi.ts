import type { KybStatus, PayoutStatus } from '@pariwisloka/shared';

const API_BASE_URL = (
  (import.meta.env.VITE_API_URL as string | undefined) || '/api/v1'
).replace(/\/+$/, '');

export const ADMIN_TOKEN_STORAGE_KEY = 'fastix_admin_token_v1';
export const ADMIN_USER_STORAGE_KEY = 'fastix_admin_user_v1';

export interface AdminProfile {
  id: string;
  email: string;
  fullName: string;
  role: string;
}

export interface AdminAuthResponse {
  accessToken: string;
  admin: AdminProfile;
}

export interface AdminKybItemDTO {
  id: string;
  userId: string;
  applicantName: string;
  applicantEmail: string;
  applicantPhone: string;
  venueName: string;
  kotaKode: string;
  venueAddress: string;
  ktpMasked: string;
  ktpPhotoUrl: string;
  npwpMasked: string;
  npwpPhotoUrl: string;
  nibNumber: string;
  bankCode: string;
  bankAccountNumber: string;
  bankAccountName: string;
  verificationStatus: KybStatus;
  rejectionReason?: string;
  venueCode?: string;
  verifiedAt?: string;
  updatedAt: string;
}

export interface AdminPayoutDTO {
  id: string;
  ownerId: string;
  ownerName: string;
  amount: number;
  adminFee: number;
  netAmount: number;
  bankCode: string;
  bankAccountNumber: string;
  bankAccountName: string;
  status: PayoutStatus;
  gatewayDisbursementId?: string;
  createdAt: string;
  transferredAt?: string;
}

export type AdminMutationType =
  | 'PAYIN_INFLOW'
  | 'HOLDING_RELEASED'
  | 'PAYOUT_WITHDRAW'
  | 'PAYOUT_REFUND';

export interface AdminMutationDTO {
  id: string;
  ownerId: string;
  ownerName: string;
  amount: number;
  type: AdminMutationType;
  description: string;
  createdAt: string;
}

export interface AdminEscrowSummaryDTO {
  totalGrossRevenue: number;
  totalPlatformFee: number;
  totalHoldingPlatform: number;
  totalPendingBalance: number;
  totalAvailableBalance: number;
  payouts: AdminPayoutDTO[];
  recentMutations: AdminMutationDTO[];
}

export interface AdminPartnerLeadDTO {
  id: string;
  venueName: string;
  kotaKode: string;
  picName: string;
  whatsapp: string;
  email: string;
  status: string;
  createdAt: string;
}

export interface AdminVenueSummaryDTO {
  id: string;
  venueCode: string;
  nama: string;
  kotaKode: string;
  lokasi: string;
  ownerName: string;
  isPublished: boolean;
  createdAt: string;
}

interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code?: string;
    message?: string;
  };
}

export class AdminUnauthorizedError extends Error {
  constructor(message = 'Sesi admin berakhir. Silakan login kembali.') {
    super(message);
    this.name = 'AdminUnauthorizedError';
  }
}

export function getStoredAdminToken(): string | null {
  try {
    return window.localStorage.getItem(ADMIN_TOKEN_STORAGE_KEY);
  } catch {
    return null;
  }
}

export function getStoredAdminProfile(): AdminProfile | null {
  try {
    const raw = window.localStorage.getItem(ADMIN_USER_STORAGE_KEY);
    if (!raw) return null;
    return JSON.parse(raw) as AdminProfile;
  } catch {
    return null;
  }
}

export function saveAdminSession(auth: AdminAuthResponse): void {
  try {
    window.localStorage.setItem(ADMIN_TOKEN_STORAGE_KEY, auth.accessToken);
    window.localStorage.setItem(ADMIN_USER_STORAGE_KEY, JSON.stringify(auth.admin));
  } catch {
    // Abaikan jika storage tidak tersedia.
  }
}

export function clearAdminSession(): void {
  try {
    window.localStorage.removeItem(ADMIN_TOKEN_STORAGE_KEY);
    window.localStorage.removeItem(ADMIN_USER_STORAGE_KEY);
  } catch {
    // Abaikan jika storage tidak tersedia.
  }
}

async function requestAdminApi<T>(
  path: string,
  options: RequestInit = {},
  requiresAuth = true,
): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  if (requiresAuth) {
    const token = getStoredAdminToken();
    if (!token) {
      clearAdminSession();
      throw new AdminUnauthorizedError();
    }
    headers.set('Authorization', `Bearer ${token}`);
  }

  let response: Response;
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      ...options,
      headers,
    });
  } catch {
    throw new Error('Gagal terhubung ke server Fastix API. Periksa koneksi backend.');
  }

  if (response.status === 401 && requiresAuth) {
    clearAdminSession();
    throw new AdminUnauthorizedError();
  }

  let payload: ApiResponse<T> | null = null;
  try {
    payload = (await response.json()) as ApiResponse<T>;
  } catch {
    if (!response.ok) {
      throw new Error(`Permintaan gagal (HTTP ${response.status}).`);
    }
    throw new Error('Respons server tidak valid.');
  }

  if (!response.ok || !payload.success || payload.data === undefined) {
    const message = payload.error?.message || `Permintaan gagal (HTTP ${response.status}).`;
    if (response.status === 401) {
      clearAdminSession();
      throw new AdminUnauthorizedError(message);
    }
    throw new Error(message);
  }

  return payload.data;
}

/** Autentikasi internal Admin HQ Fastix. */
export async function adminLogin(email: string, password: string): Promise<AdminAuthResponse> {
  const data = await requestAdminApi<AdminAuthResponse>(
    '/admin/auth/login',
    {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    },
    false,
  );
  saveAdminSession(data);
  return data;
}

/** Mengambil daftar pengajuan KYB mitra dengan filter status opsional. */
export async function fetchKybSubmissions(status?: string): Promise<AdminKybItemDTO[]> {
  const query = status && status !== 'ALL' ? `?status=${encodeURIComponent(status)}` : '';
  return requestAdminApi<AdminKybItemDTO[]>(`/admin/kyb${query}`);
}

/** Memutuskan persetujuan atau penolakan berkas KYB mitra. */
export async function decideKyb(
  id: string,
  decision: 'APPROVED' | 'REJECTED',
  reason?: string,
): Promise<AdminKybItemDTO> {
  return requestAdminApi<AdminKybItemDTO>(`/admin/kyb/${encodeURIComponent(id)}/decision`, {
    method: 'PATCH',
    body: JSON.stringify({
      decision,
      reason: reason ?? '',
    }),
  });
}

/** Mengambil ringkasan escrow platform, daftar payout, dan mutasi terbaru. */
export async function fetchEscrowSummary(): Promise<AdminEscrowSummaryDTO> {
  return requestAdminApi<AdminEscrowSummaryDTO>('/admin/escrow');
}

/** Memperbarui status pencairan payout mitra. */
export async function updatePayoutStatus(
  id: string,
  status: 'PROCESSING' | 'SUCCESS' | 'FAILED',
  gatewayDisbursementId?: string,
): Promise<AdminPayoutDTO> {
  return requestAdminApi<AdminPayoutDTO>(`/admin/payouts/${encodeURIComponent(id)}/status`, {
    method: 'PATCH',
    body: JSON.stringify({
      status,
      gatewayDisbursementId: gatewayDisbursementId ?? '',
    }),
  });
}

/** Mengambil daftar prospek calon mitra dari landing page. */
export async function fetchPartnerLeads(): Promise<AdminPartnerLeadDTO[]> {
  return requestAdminApi<AdminPartnerLeadDTO[]>('/admin/partner-leads');
}

/** Mengambil daftar semua destinasi wisata untuk moderasi publikasi. */
export async function fetchAdminVenues(): Promise<AdminVenueSummaryDTO[]> {
  return requestAdminApi<AdminVenueSummaryDTO[]>('/admin/venues');
}

/** Mengubah status publikasi destinasi wisata. */
export async function updateVenuePublish(
  id: string,
  isPublished: boolean,
): Promise<AdminVenueSummaryDTO> {
  return requestAdminApi<AdminVenueSummaryDTO>(`/admin/venues/${encodeURIComponent(id)}/publish`, {
    method: 'PATCH',
    body: JSON.stringify({ isPublished }),
  });
}
