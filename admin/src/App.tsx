import { useCallback, useEffect, useState } from 'react';
import { formatRupiah, StatusBadge, type KybStatus, type PayoutStatus } from '@pariwisloka/shared';
import {
  adminLogin,
  AdminUnauthorizedError,
  clearAdminSession,
  decideKyb,
  fetchAdminVenues,
  fetchEscrowSummary,
  fetchKybSubmissions,
  fetchPartnerLeads,
  getStoredAdminProfile,
  getStoredAdminToken,
  updatePayoutStatus,
  updateVenuePublish,
  type AdminEscrowSummaryDTO,
  type AdminKybItemDTO,
  type AdminPartnerLeadDTO,
  type AdminProfile,
  type AdminVenueSummaryDTO,
} from './services/adminApi';

type AdminTab = 'kyb' | 'escrow' | 'venues' | 'leads';
type KybFilter = 'ALL' | 'PENDING' | 'APPROVED' | 'REJECTED';

interface FeedbackBanner {
  type: 'success' | 'error';
  message: string;
}

const TAB_ITEMS: ReadonlyArray<{ id: AdminTab; label: string; icon: string }> = [
  { id: 'kyb', label: 'Verifikasi KYB', icon: 'verified_user' },
  { id: 'escrow', label: 'Escrow & Payout', icon: 'account_balance_wallet' },
  { id: 'venues', label: 'Destinasi Wisata', icon: 'location_on' },
  { id: 'leads', label: 'Prospek Mitra', icon: 'handshake' },
];

const KYB_FILTER_OPTIONS: ReadonlyArray<{ value: KybFilter; label: string }> = [
  { value: 'ALL', label: 'Semua' },
  { value: 'PENDING', label: 'Menunggu' },
  { value: 'APPROVED', label: 'Disetujui' },
  { value: 'REJECTED', label: 'Ditolak' },
];

function formatDateTime(iso: string): string {
  if (!iso) return '-';
  const parsed = new Date(iso);
  if (Number.isNaN(parsed.getTime())) return iso;
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(parsed);
}

export default function App() {
  const [adminUser, setAdminUser] = useState<AdminProfile | null>(() => {
    const token = getStoredAdminToken();
    const profile = getStoredAdminProfile();
    return token && profile ? profile : null;
  });

  const [email, setEmail] = useState('admin@fastix.id');
  const [password, setPassword] = useState('');
  const [loginLoading, setLoginLoading] = useState(false);
  const [loginError, setLoginError] = useState('');

  const [tab, setTab] = useState<AdminTab>('kyb');
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [feedback, setFeedback] = useState<FeedbackBanner | null>(null);

  const [kybFilter, setKybFilter] = useState<KybFilter>('ALL');
  const [submissions, setSubmissions] = useState<AdminKybItemDTO[]>([]);
  const [kybLoading, setKybLoading] = useState(false);
  const [kybError, setKybError] = useState('');
  const [kybActionId, setKybActionId] = useState<string | null>(null);

  const [rejectTarget, setRejectTarget] = useState<AdminKybItemDTO | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [rejectError, setRejectError] = useState('');

  const [escrow, setEscrow] = useState<AdminEscrowSummaryDTO | null>(null);
  const [escrowLoading, setEscrowLoading] = useState(false);
  const [escrowError, setEscrowError] = useState('');
  const [payoutActionId, setPayoutActionId] = useState<string | null>(null);

  const [venues, setVenues] = useState<AdminVenueSummaryDTO[]>([]);
  const [venuesLoading, setVenuesLoading] = useState(false);
  const [venuesError, setVenuesError] = useState('');
  const [venueActionId, setVenueActionId] = useState<string | null>(null);

  const [leads, setLeads] = useState<AdminPartnerLeadDTO[]>([]);
  const [leadsLoading, setLeadsLoading] = useState(false);
  const [leadsError, setLeadsError] = useState('');

  const handleAuthError = useCallback((err: unknown): boolean => {
    if (err instanceof AdminUnauthorizedError) {
      setAdminUser(null);
      setLoginError(err.message);
      setFeedback(null);
      return true;
    }
    return false;
  }, []);

  const loadKyb = useCallback(
    async (filter: KybFilter) => {
      setKybLoading(true);
      setKybError('');
      try {
        const data = await fetchKybSubmissions(filter);
        setSubmissions(data);
      } catch (err) {
        if (!handleAuthError(err)) {
          setKybError(err instanceof Error ? err.message : 'Gagal memuat daftar KYB.');
        }
      } finally {
        setKybLoading(false);
      }
    },
    [handleAuthError],
  );

  const loadEscrow = useCallback(async () => {
    setEscrowLoading(true);
    setEscrowError('');
    try {
      const data = await fetchEscrowSummary();
      setEscrow(data);
    } catch (err) {
      if (!handleAuthError(err)) {
        setEscrowError(err instanceof Error ? err.message : 'Gagal memuat ringkasan escrow.');
      }
    } finally {
      setEscrowLoading(false);
    }
  }, [handleAuthError]);

  const loadVenues = useCallback(async () => {
    setVenuesLoading(true);
    setVenuesError('');
    try {
      const data = await fetchAdminVenues();
      setVenues(data);
    } catch (err) {
      if (!handleAuthError(err)) {
        setVenuesError(err instanceof Error ? err.message : 'Gagal memuat daftar destinasi.');
      }
    } finally {
      setVenuesLoading(false);
    }
  }, [handleAuthError]);

  const loadLeads = useCallback(async () => {
    setLeadsLoading(true);
    setLeadsError('');
    try {
      const data = await fetchPartnerLeads();
      setLeads(data);
    } catch (err) {
      if (!handleAuthError(err)) {
        setLeadsError(err instanceof Error ? err.message : 'Gagal memuat daftar prospek mitra.');
      }
    } finally {
      setLeadsLoading(false);
    }
  }, [handleAuthError]);

  useEffect(() => {
    if (!adminUser) return;
    if (tab === 'kyb') {
      void loadKyb(kybFilter);
    } else if (tab === 'escrow') {
      void loadEscrow();
    } else if (tab === 'venues') {
      void loadVenues();
    } else if (tab === 'leads') {
      void loadLeads();
    }
  }, [adminUser, tab, kybFilter, loadKyb, loadEscrow, loadVenues, loadLeads]);

  useEffect(() => {
    if (!rejectTarget) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setRejectTarget(null);
        setRejectReason('');
        setRejectError('');
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [rejectTarget]);

  const handleRefresh = () => {
    setFeedback(null);
    if (tab === 'kyb') {
      void loadKyb(kybFilter);
    } else if (tab === 'escrow') {
      void loadEscrow();
    } else if (tab === 'venues') {
      void loadVenues();
    } else {
      void loadLeads();
    }
  };

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoginError('');
    if (!email.trim() || !password.trim()) {
      setLoginError('Email dan kata sandi wajib diisi.');
      return;
    }
    setLoginLoading(true);
    try {
      const auth = await adminLogin(email.trim(), password);
      setAdminUser(auth.admin);
      setPassword('');
      setFeedback(null);
    } catch (err) {
      setLoginError(err instanceof Error ? err.message : 'Login admin gagal.');
    } finally {
      setLoginLoading(false);
    }
  };

  const handleLogout = () => {
    clearAdminSession();
    setAdminUser(null);
    setPassword('');
    setFeedback(null);
    setMobileMenuOpen(false);
  };

  const handleApproveKyb = async (item: AdminKybItemDTO) => {
    setKybActionId(item.id);
    setFeedback(null);
    try {
      const updated = await decideKyb(item.id, 'APPROVED');
      setSubmissions((prev) =>
        prev
          .map((row) => (row.id === updated.id ? updated : row))
          .filter((row) => kybFilter === 'ALL' || row.verificationStatus === kybFilter),
      );
      setFeedback({
        type: 'success',
        message: `Mitra ${item.venueName} disetujui dan diaktifkan.`,
      });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({
          type: 'error',
          message: err instanceof Error ? err.message : 'Gagal menyetujui pengajuan KYB.',
        });
      }
    } finally {
      setKybActionId(null);
    }
  };

  const handleRejectKyb = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!rejectTarget) return;
    const reason = rejectReason.trim();
    if (!reason) {
      setRejectError('Alasan penolakan wajib diisi.');
      return;
    }

    setKybActionId(rejectTarget.id);
    setRejectError('');
    setFeedback(null);
    try {
      const updated = await decideKyb(rejectTarget.id, 'REJECTED', reason);
      setSubmissions((prev) =>
        prev
          .map((row) => (row.id === updated.id ? updated : row))
          .filter((row) => kybFilter === 'ALL' || row.verificationStatus === kybFilter),
      );
      setFeedback({
        type: 'success',
        message: `Pengajuan KYB ${rejectTarget.venueName} ditolak.`,
      });
      setRejectTarget(null);
      setRejectReason('');
    } catch (err) {
      if (!handleAuthError(err)) {
        setRejectError(err instanceof Error ? err.message : 'Gagal mengirim penolakan KYB.');
      }
    } finally {
      setKybActionId(null);
    }
  };

  const handleUpdatePayout = async (
    payoutId: string,
    nextStatus: 'PROCESSING' | 'SUCCESS' | 'FAILED',
  ) => {
    setPayoutActionId(payoutId);
    setFeedback(null);
    try {
      const updated = await updatePayoutStatus(payoutId, nextStatus);
      setEscrow((prev) => {
        if (!prev) return prev;
        return {
          ...prev,
          payouts: prev.payouts.map((po) => (po.id === updated.id ? updated : po)),
        };
      });
      void loadEscrow();
      const statusLabel =
        nextStatus === 'PROCESSING'
          ? 'sedang diproses'
          : nextStatus === 'SUCCESS'
            ? 'ditandai sukses'
            : 'ditandai gagal dan saldo dikembalikan';
      setFeedback({
        type: 'success',
        message: `Payout ${payoutId} berhasil ${statusLabel}.`,
      });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({
          type: 'error',
          message: err instanceof Error ? err.message : 'Gagal memperbarui status payout.',
        });
      }
    } finally {
      setPayoutActionId(null);
    }
  };

  const handleToggleVenuePublish = async (venue: AdminVenueSummaryDTO) => {
    setVenueActionId(venue.id);
    setFeedback(null);
    try {
      const updated = await updateVenuePublish(venue.id, !venue.isPublished);
      setVenues((prev) => prev.map((v) => (v.id === updated.id ? updated : v)));
      setFeedback({
        type: 'success',
        message: updated.isPublished
          ? `Destinasi ${updated.nama} kini dipublikasikan.`
          : `Destinasi ${updated.nama} disembunyikan dari katalog.`,
      });
    } catch (err) {
      if (!handleAuthError(err)) {
        setFeedback({
          type: 'error',
          message: err instanceof Error ? err.message : 'Gagal mengubah status publikasi destinasi.',
        });
      }
    } finally {
      setVenueActionId(null);
    }
  };

  if (!adminUser) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center p-4">
        <main className="w-full max-w-md bg-white border border-gray-200 rounded-2xl p-6 sm:p-8 space-y-6">
          <div>
            <p className="text-xs font-bold uppercase tracking-wider text-gray-600">
              Internal Private Panel
            </p>
            <h1 className="text-2xl font-extrabold text-gray-900 mt-1">Fastix HQ</h1>
            <p className="text-sm text-gray-600 mt-1">
              Masuk dengan akun Admin HQ untuk verifikasi KYB mitra, pengawasan escrow, dan moderasi katalog.
            </p>
          </div>

          {loginError && (
            <div
              role="alert"
              className="rounded-xl bg-red-50 border border-red-200 px-3.5 py-3 text-sm font-medium text-red-800"
            >
              {loginError}
            </div>
          )}

          <form onSubmit={handleLogin} className="space-y-4">
            <div className="space-y-1.5">
              <label
                htmlFor="hq-email"
                className="block text-xs font-bold uppercase tracking-wider text-gray-700"
              >
                Email Internal
              </label>
              <input
                id="hq-email"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                autoComplete="username"
                required
                className="w-full min-h-[44px] px-3.5 rounded-xl bg-gray-50 border border-gray-300 text-sm text-gray-900"
              />
            </div>

            <div className="space-y-1.5">
              <label
                htmlFor="hq-pass"
                className="block text-xs font-bold uppercase tracking-wider text-gray-700"
              >
                Kata Sandi
              </label>
              <input
                id="hq-pass"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Masukkan kata sandi admin"
                autoComplete="current-password"
                required
                className="w-full min-h-[44px] px-3.5 rounded-xl bg-gray-50 border border-gray-300 text-sm text-gray-900"
              />
            </div>

            <button
              type="submit"
              disabled={loginLoading}
              className="w-full min-h-[44px] px-4 py-3 rounded-xl bg-gray-900 hover:bg-black disabled:opacity-60 text-white text-sm font-bold transition-colors"
            >
              {loginLoading ? 'Memverifikasi...' : 'Masuk ke Fastix HQ'}
            </button>
          </form>
        </main>
      </div>
    );
  }

  const isCurrentTabLoading =
    (tab === 'kyb' && kybLoading) ||
    (tab === 'escrow' && escrowLoading) ||
    (tab === 'venues' && venuesLoading) ||
    (tab === 'leads' && leadsLoading);

  return (
    <div className="min-h-screen flex flex-col md:flex-row bg-gray-50 text-gray-900 overflow-x-hidden">
      <aside className="hidden md:flex md:w-64 md:shrink-0 md:flex-col bg-white border-r border-gray-200 p-4 justify-between">
        <div className="space-y-6">
          <div className="px-2 pt-2">
            <p className="text-xs font-bold uppercase tracking-wider text-gray-600">Internal Panel</p>
            <p className="text-lg font-extrabold text-gray-900">Fastix HQ</p>
            <p className="text-xs text-gray-600 mt-1 truncate">{adminUser.email}</p>
          </div>

          <nav aria-label="Menu Admin Fastix HQ" className="space-y-1.5">
            {TAB_ITEMS.map((item) => {
              const active = tab === item.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setTab(item.id)}
                  className={`w-full min-h-[44px] flex items-center gap-2.5 text-left px-3.5 py-2.5 rounded-xl text-sm font-bold transition-colors ${
                    active ? 'bg-gray-900 text-white' : 'text-gray-700 hover:bg-gray-100'
                  }`}
                >
                  <span className="material-symbols-outlined text-[20px]" aria-hidden="true">
                    {item.icon}
                  </span>
                  <span>{item.label}</span>
                </button>
              );
            })}
          </nav>
        </div>

        <button
          type="button"
          onClick={handleLogout}
          className="w-full min-h-[44px] px-3.5 py-2.5 rounded-xl border border-gray-300 hover:bg-gray-100 text-xs font-bold text-gray-800"
        >
          Keluar HQ
        </button>
      </aside>

      <header className="md:hidden bg-white border-b border-gray-200 px-4 py-2 flex items-center justify-between gap-2">
        <div className="min-w-0">
          <span className="font-extrabold text-base text-gray-900 block truncate">Fastix HQ</span>
          <span className="text-xs text-gray-600 block truncate">{adminUser.email}</span>
        </div>
        <button
          type="button"
          onClick={() => setMobileMenuOpen((v) => !v)}
          aria-expanded={mobileMenuOpen}
          aria-controls="mobile-admin-nav"
          className="min-h-[44px] px-3.5 py-2 rounded-xl border border-gray-300 text-xs font-bold text-gray-800 shrink-0"
        >
          {mobileMenuOpen ? 'Tutup Menu' : 'Menu'}
        </button>
      </header>

      {mobileMenuOpen && (
        <nav
          id="mobile-admin-nav"
          aria-label="Navigasi Mobile Admin Fastix HQ"
          className="md:hidden bg-white border-b border-gray-200 p-3 flex flex-col gap-2"
        >
          {TAB_ITEMS.map((item) => {
            const active = tab === item.id;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => {
                  setTab(item.id);
                  setMobileMenuOpen(false);
                }}
                className={`min-h-[44px] flex items-center gap-2.5 text-left px-3.5 py-2 rounded-xl text-sm font-bold ${
                  active ? 'bg-gray-900 text-white' : 'bg-gray-100 text-gray-800'
                }`}
              >
                <span className="material-symbols-outlined text-[20px]" aria-hidden="true">
                  {item.icon}
                </span>
                <span>{item.label}</span>
              </button>
            );
          })}
          <button
            type="button"
            onClick={handleLogout}
            className="min-h-[44px] text-left px-3.5 py-2 rounded-xl border border-red-200 bg-red-50 text-xs font-bold text-red-800"
          >
            Keluar HQ
          </button>
        </nav>
      )}

      <main className="flex-1 min-w-0 p-4 sm:p-8 max-w-6xl space-y-6">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-xs font-semibold text-gray-600">
            Admin: <span className="text-gray-900 font-bold">{adminUser.fullName}</span>
          </p>
          <button
            type="button"
            onClick={handleRefresh}
            disabled={isCurrentTabLoading}
            className="min-h-[44px] inline-flex items-center gap-1.5 px-4 py-2 rounded-xl border border-gray-300 bg-white hover:bg-gray-100 disabled:opacity-60 text-xs font-bold text-gray-800"
          >
            <span className="material-symbols-outlined text-[18px]" aria-hidden="true">
              refresh
            </span>
            <span>{isCurrentTabLoading ? 'Memuat...' : 'Muat Ulang'}</span>
          </button>
        </div>

        {feedback && (
          <div
            role={feedback.type === 'error' ? 'alert' : 'status'}
            className={`flex items-start justify-between gap-3 rounded-xl border px-4 py-3 text-sm font-medium ${
              feedback.type === 'error'
                ? 'bg-red-50 border-red-200 text-red-800'
                : 'bg-emerald-50 border-emerald-200 text-emerald-900'
            }`}
          >
            <span>{feedback.message}</span>
            <button
              type="button"
              onClick={() => setFeedback(null)}
              aria-label="Tutup notifikasi"
              className="min-h-[44px] min-w-[44px] -my-2 -mr-2 inline-flex items-center justify-center rounded-lg hover:bg-black/5 text-xs font-bold shrink-0"
            >
              Tutup
            </button>
          </div>
        )}

        {tab === 'kyb' && (
          <section className="space-y-5">
            <div className="space-y-1">
              <h1 className="text-2xl font-extrabold text-gray-900">
                Antrean Verifikasi Legalitas (KYB)
              </h1>
              <p className="text-sm text-gray-600">
                Persetujuan mengaktifkan akun mitra dan menerbitkan kode destinasi resmi.
              </p>
            </div>

            <div className="flex flex-wrap gap-2" role="group" aria-label="Filter status KYB">
              {KYB_FILTER_OPTIONS.map((option) => {
                const selected = kybFilter === option.value;
                return (
                  <button
                    key={option.value}
                    type="button"
                    onClick={() => setKybFilter(option.value)}
                    aria-pressed={selected}
                    className={`min-h-[44px] px-4 py-2 rounded-xl text-xs font-bold transition-colors ${
                      selected
                        ? 'bg-gray-900 text-white'
                        : 'bg-white border border-gray-300 text-gray-700 hover:bg-gray-100'
                    }`}
                  >
                    {option.label} ({option.value})
                  </button>
                );
              })}
            </div>

            {kybLoading && (
              <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                Memuat daftar pengajuan KYB mitra...
              </div>
            )}

            {!kybLoading && kybError && (
              <div
                role="alert"
                className="bg-red-50 border border-red-200 rounded-2xl p-5 flex flex-wrap items-center justify-between gap-3"
              >
                <p className="text-sm font-medium text-red-800">{kybError}</p>
                <button
                  type="button"
                  onClick={() => void loadKyb(kybFilter)}
                  className="min-h-[44px] px-4 py-2 rounded-xl bg-gray-900 text-white text-xs font-bold"
                >
                  Coba Lagi
                </button>
              </div>
            )}

            {!kybLoading && !kybError && submissions.length === 0 && (
              <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                Belum ada pengajuan KYB untuk filter status {kybFilter}.
              </div>
            )}

            {!kybLoading && !kybError && submissions.length > 0 && (
              <div className="space-y-4">
                {submissions.map((item) => {
                  const status: KybStatus = item.verificationStatus;
                  const busy = kybActionId === item.id;
                  return (
                    <article
                      key={item.id}
                      className="bg-white border border-gray-200 rounded-2xl p-5 space-y-4"
                    >
                      <div className="flex flex-wrap items-start justify-between gap-3">
                        <div className="min-w-0 space-y-1">
                          <p className="text-xs font-bold text-gray-600">
                            {item.venueCode || 'MENUNGGU KODE'} · {item.kotaKode.toUpperCase()}
                          </p>
                          <h2 className="text-lg font-bold text-gray-900 break-words">
                            {item.venueName}
                          </h2>
                          <p className="text-xs text-gray-600 break-words">{item.venueAddress}</p>
                        </div>
                        <StatusBadge module="kyb" status={status} />
                      </div>

                      <div className="grid grid-cols-1 md:grid-cols-2 gap-3 p-3.5 rounded-xl bg-gray-50 border border-gray-200 text-xs">
                        <div className="space-y-1 min-w-0">
                          <span className="block font-bold text-gray-600 uppercase">Pengaju</span>
                          <p className="font-semibold text-gray-900 break-words">
                            {item.applicantName}
                          </p>
                          <p className="text-gray-700 break-all">{item.applicantEmail}</p>
                          <p className="text-gray-700">{item.applicantPhone}</p>
                        </div>
                        <div className="space-y-1 min-w-0">
                          <span className="block font-bold text-gray-600 uppercase">
                            Legalitas &amp; Rekening Payout
                          </span>
                          <p className="font-semibold text-gray-900">
                            NIB: {item.nibNumber || '-'}
                          </p>
                          <p className="text-gray-700">
                            KTP: {item.ktpMasked || '-'} · NPWP: {item.npwpMasked || '-'}
                          </p>
                          <p className="text-gray-700 break-words">
                            {item.bankCode} · {item.bankAccountNumber} · a.n. {item.bankAccountName}
                          </p>
                        </div>
                      </div>

                      <p className="text-xs text-gray-600">
                        Diperbarui: {formatDateTime(item.updatedAt)}
                      </p>

                      {item.rejectionReason && (
                        <p className="text-xs font-semibold text-red-800 bg-red-50 border border-red-200 p-3 rounded-xl">
                          Alasan Penolakan: {item.rejectionReason}
                        </p>
                      )}

                      {status === 'PENDING' && (
                        <div className="flex flex-wrap gap-2.5 pt-1">
                          <button
                            type="button"
                            disabled={busy}
                            onClick={() => void handleApproveKyb(item)}
                            className="min-h-[44px] px-4 py-2.5 rounded-xl bg-gray-900 hover:bg-black disabled:opacity-60 text-white text-xs font-bold"
                          >
                            {busy ? 'Memproses...' : 'Setujui & Aktifkan Mitra'}
                          </button>
                          <button
                            type="button"
                            disabled={busy}
                            onClick={() => {
                              setRejectTarget(item);
                              setRejectReason('');
                              setRejectError('');
                            }}
                            className="min-h-[44px] px-4 py-2.5 rounded-xl border border-gray-300 hover:bg-gray-100 disabled:opacity-60 text-gray-800 text-xs font-bold"
                          >
                            Tolak Pengajuan
                          </button>
                        </div>
                      )}
                    </article>
                  );
                })}
              </div>
            )}
          </section>
        )}

        {tab === 'escrow' && (
          <section className="space-y-6">
            <div className="space-y-1">
              <h1 className="text-2xl font-extrabold text-gray-900">
                Pengawasan Escrow &amp; Payout
              </h1>
              <p className="text-sm text-gray-600">
                Pantau omzet lunas, dana holding platform, saldo owner, dan proses pencairan payout.
              </p>
            </div>

            {escrowLoading && (
              <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                Memuat data escrow dan permintaan payout...
              </div>
            )}

            {!escrowLoading && escrowError && (
              <div
                role="alert"
                className="bg-red-50 border border-red-200 rounded-2xl p-5 flex flex-wrap items-center justify-between gap-3"
              >
                <p className="text-sm font-medium text-red-800">{escrowError}</p>
                <button
                  type="button"
                  onClick={() => void loadEscrow()}
                  className="min-h-[44px] px-4 py-2 rounded-xl bg-gray-900 text-white text-xs font-bold"
                >
                  Coba Lagi
                </button>
              </div>
            )}

            {!escrowLoading && !escrowError && escrow && (
              <>
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
                  <div className="bg-white border border-gray-200 rounded-2xl p-4 space-y-1">
                    <p className="text-xs font-bold uppercase text-gray-600">Total Omzet Lunas</p>
                    <p className="text-xl font-extrabold text-gray-900">
                      {formatRupiah(escrow.totalGrossRevenue)}
                    </p>
                  </div>
                  <div className="bg-white border border-gray-200 rounded-2xl p-4 space-y-1">
                    <p className="text-xs font-bold uppercase text-gray-600">Platform Fee</p>
                    <p className="text-xl font-extrabold text-gray-900">
                      {formatRupiah(escrow.totalPlatformFee)}
                    </p>
                  </div>
                  <div className="bg-white border border-gray-200 rounded-2xl p-4 space-y-1">
                    <p className="text-xs font-bold uppercase text-gray-600">
                      Saldo Holding Platform
                    </p>
                    <p className="text-xl font-extrabold text-gray-900">
                      {formatRupiah(escrow.totalHoldingPlatform)}
                    </p>
                  </div>
                  <div className="bg-white border border-gray-200 rounded-2xl p-4 space-y-1">
                    <p className="text-xs font-bold uppercase text-gray-600">
                      Saldo Pending &amp; Siap Tarik Owner
                    </p>
                    <p className="text-xl font-extrabold text-gray-900">
                      {formatRupiah(escrow.totalPendingBalance + escrow.totalAvailableBalance)}
                    </p>
                    <p className="text-xs text-gray-600">
                      Pending {formatRupiah(escrow.totalPendingBalance)} · Siap Tarik{' '}
                      {formatRupiah(escrow.totalAvailableBalance)}
                    </p>
                  </div>
                </div>

                <div className="space-y-3">
                  <h2 className="text-lg font-extrabold text-gray-900">Permintaan Payout</h2>
                  {escrow.payouts.length === 0 ? (
                    <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                      Belum ada permintaan pencairan dana dari mitra owner.
                    </div>
                  ) : (
                    <div className="space-y-3">
                      {escrow.payouts.map((po) => {
                        const status: PayoutStatus = po.status;
                        const busy = payoutActionId === po.id;
                        const canAct = status === 'PENDING' || status === 'PROCESSING';
                        return (
                          <article
                            key={po.id}
                            className="bg-white border border-gray-200 rounded-2xl p-4 sm:p-5 space-y-3"
                          >
                            <div className="flex flex-wrap items-start justify-between gap-3">
                              <div className="min-w-0 space-y-0.5">
                                <p className="text-sm font-bold text-gray-900">{po.ownerName}</p>
                                <p className="text-xs text-gray-600 break-words">
                                  {po.bankCode} · {po.bankAccountNumber} · a.n. {po.bankAccountName}
                                </p>
                                <p className="text-xs text-gray-600">
                                  Diajukan: {formatDateTime(po.createdAt)}
                                </p>
                              </div>
                              <StatusBadge module="payout" status={status} size="sm" />
                            </div>

                            <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 p-3 rounded-xl bg-gray-50 border border-gray-200 text-xs">
                              <div>
                                <span className="block text-gray-600 font-semibold">Nominal</span>
                                <span className="font-bold text-gray-900">
                                  {formatRupiah(po.amount)}
                                </span>
                              </div>
                              <div>
                                <span className="block text-gray-600 font-semibold">Biaya Admin</span>
                                <span className="font-bold text-gray-900">
                                  {formatRupiah(po.adminFee)}
                                </span>
                              </div>
                              <div>
                                <span className="block text-gray-600 font-semibold">Dana Bersih</span>
                                <span className="font-bold text-gray-900">
                                  {formatRupiah(po.netAmount)}
                                </span>
                              </div>
                            </div>

                            {canAct && (
                              <div className="flex flex-wrap gap-2">
                                {status === 'PENDING' && (
                                  <button
                                    type="button"
                                    disabled={busy}
                                    onClick={() => void handleUpdatePayout(po.id, 'PROCESSING')}
                                    className="min-h-[44px] px-3.5 py-2 rounded-xl border border-gray-300 bg-white hover:bg-gray-100 disabled:opacity-60 text-xs font-bold text-gray-800"
                                  >
                                    Proses
                                  </button>
                                )}
                                <button
                                  type="button"
                                  disabled={busy}
                                  onClick={() => void handleUpdatePayout(po.id, 'SUCCESS')}
                                  className="min-h-[44px] px-3.5 py-2 rounded-xl bg-gray-900 hover:bg-black disabled:opacity-60 text-xs font-bold text-white"
                                >
                                  Tandai Sukses
                                </button>
                                <button
                                  type="button"
                                  disabled={busy}
                                  onClick={() => void handleUpdatePayout(po.id, 'FAILED')}
                                  className="min-h-[44px] px-3.5 py-2 rounded-xl border border-red-300 bg-red-50 hover:bg-red-100 disabled:opacity-60 text-xs font-bold text-red-800"
                                >
                                  Tandai Gagal &amp; Refund
                                </button>
                              </div>
                            )}
                          </article>
                        );
                      })}
                    </div>
                  )}
                </div>

                <div className="space-y-3">
                  <h2 className="text-lg font-extrabold text-gray-900">Mutasi Saldo Terbaru</h2>
                  {escrow.recentMutations.length === 0 ? (
                    <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                      Belum ada catatan mutasi saldo terbaru.
                    </div>
                  ) : (
                    <div className="bg-white border border-gray-200 rounded-2xl divide-y divide-gray-200">
                      {escrow.recentMutations.map((mut) => (
                        <div
                          key={mut.id}
                          className="p-4 flex flex-wrap items-start justify-between gap-3"
                        >
                          <div className="min-w-0 space-y-1">
                            <div className="flex flex-wrap items-center gap-2">
                              <StatusBadge module="mutation" status={mut.type} size="sm" />
                              <span className="text-xs font-bold text-gray-900">
                                {mut.ownerName}
                              </span>
                            </div>
                            <p className="text-xs text-gray-700 break-words">{mut.description}</p>
                            <p className="text-xs text-gray-600">{formatDateTime(mut.createdAt)}</p>
                          </div>
                          <span className="text-sm font-extrabold text-gray-900 shrink-0">
                            {formatRupiah(mut.amount)}
                          </span>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              </>
            )}
          </section>
        )}

        {tab === 'venues' && (
          <section className="space-y-5">
            <div className="space-y-1">
              <h1 className="text-2xl font-extrabold text-gray-900">Destinasi Wisata</h1>
              <p className="text-sm text-gray-600">
                Kelola status tayang destinasi wisata pada katalog publik Fastix.
              </p>
            </div>

            {venuesLoading && (
              <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                Memuat daftar destinasi wisata...
              </div>
            )}

            {!venuesLoading && venuesError && (
              <div
                role="alert"
                className="bg-red-50 border border-red-200 rounded-2xl p-5 flex flex-wrap items-center justify-between gap-3"
              >
                <p className="text-sm font-medium text-red-800">{venuesError}</p>
                <button
                  type="button"
                  onClick={() => void loadVenues()}
                  className="min-h-[44px] px-4 py-2 rounded-xl bg-gray-900 text-white text-xs font-bold"
                >
                  Coba Lagi
                </button>
              </div>
            )}

            {!venuesLoading && !venuesError && venues.length === 0 && (
              <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                Belum ada destinasi wisata terdaftar di sistem.
              </div>
            )}

            {!venuesLoading && !venuesError && venues.length > 0 && (
              <div className="space-y-3">
                {venues.map((venue) => {
                  const busy = venueActionId === venue.id;
                  return (
                    <article
                      key={venue.id}
                      className="bg-white border border-gray-200 rounded-2xl p-4 sm:p-5 flex flex-wrap items-center justify-between gap-4"
                    >
                      <div className="min-w-0 space-y-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <span className="text-xs font-bold text-gray-600">
                            {venue.venueCode} · {venue.kotaKode.toUpperCase()}
                          </span>
                          <span
                            className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-bold border ${
                              venue.isPublished
                                ? 'bg-emerald-50 text-emerald-900 border-emerald-200'
                                : 'bg-gray-100 text-gray-800 border-gray-300'
                            }`}
                          >
                            {venue.isPublished ? 'Tayang Publik' : 'Disembunyikan'}
                          </span>
                        </div>
                        <h2 className="text-base font-bold text-gray-900 break-words">
                          {venue.nama}
                        </h2>
                        <p className="text-xs text-gray-600 break-words">
                          {venue.lokasi} · Owner: {venue.ownerName}
                        </p>
                      </div>

                      <button
                        type="button"
                        disabled={busy}
                        onClick={() => void handleToggleVenuePublish(venue)}
                        className={`min-h-[44px] px-4 py-2.5 rounded-xl text-xs font-bold transition-colors disabled:opacity-60 ${
                          venue.isPublished
                            ? 'border border-gray-300 bg-white hover:bg-gray-100 text-gray-800'
                            : 'bg-gray-900 hover:bg-black text-white'
                        }`}
                      >
                        {busy
                          ? 'Menyimpan...'
                          : venue.isPublished
                            ? 'Sembunyikan'
                            : 'Publikasikan'}
                      </button>
                    </article>
                  );
                })}
              </div>
            )}
          </section>
        )}

        {tab === 'leads' && (
          <section className="space-y-5">
            <div className="space-y-1">
              <h1 className="text-2xl font-extrabold text-gray-900">Prospek Mitra</h1>
              <p className="text-sm text-gray-600">
                Daftar pengajuan calon mitra yang masuk melalui formulir Landing Page Fastix.
              </p>
            </div>

            {leadsLoading && (
              <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                Memuat daftar prospek mitra...
              </div>
            )}

            {!leadsLoading && leadsError && (
              <div
                role="alert"
                className="bg-red-50 border border-red-200 rounded-2xl p-5 flex flex-wrap items-center justify-between gap-3"
              >
                <p className="text-sm font-medium text-red-800">{leadsError}</p>
                <button
                  type="button"
                  onClick={() => void loadLeads()}
                  className="min-h-[44px] px-4 py-2 rounded-xl bg-gray-900 text-white text-xs font-bold"
                >
                  Coba Lagi
                </button>
              </div>
            )}

            {!leadsLoading && !leadsError && leads.length === 0 && (
              <div className="bg-white border border-gray-200 rounded-2xl p-6 text-sm text-gray-600">
                Belum ada prospek mitra yang masuk dari Landing Page.
              </div>
            )}

            {!leadsLoading && !leadsError && leads.length > 0 && (
              <div className="space-y-3">
                {leads.map((lead) => (
                  <article
                    key={lead.id}
                    className="bg-white border border-gray-200 rounded-2xl p-4 sm:p-5 space-y-2"
                  >
                    <div className="flex flex-wrap items-start justify-between gap-2">
                      <div className="min-w-0">
                        <p className="text-xs font-bold uppercase text-gray-600">
                          {lead.kotaKode.toUpperCase()}
                        </p>
                        <h2 className="text-base font-bold text-gray-900 break-words">
                          {lead.venueName}
                        </h2>
                      </div>
                      <span className="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-bold bg-gray-100 text-gray-800 border border-gray-300">
                        {lead.status}
                      </span>
                    </div>

                    <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 text-xs text-gray-700 pt-1">
                      <div>
                        <span className="block font-bold text-gray-600 uppercase">PIC</span>
                        <span className="font-semibold text-gray-900">{lead.picName}</span>
                      </div>
                      <div>
                        <span className="block font-bold text-gray-600 uppercase">WhatsApp</span>
                        <span className="font-semibold text-gray-900">{lead.whatsapp}</span>
                      </div>
                      <div className="min-w-0">
                        <span className="block font-bold text-gray-600 uppercase">Email</span>
                        <span className="font-semibold text-gray-900 break-all">{lead.email}</span>
                      </div>
                    </div>

                    <p className="text-xs text-gray-600">
                      Masuk: {formatDateTime(lead.createdAt)}
                    </p>
                  </article>
                ))}
              </div>
            )}
          </section>
        )}
      </main>

      {rejectTarget && (
        <div
          role="dialog"
          aria-modal="true"
          aria-labelledby="reject-title"
          className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4"
        >
          <form
            onSubmit={handleRejectKyb}
            className="w-full max-w-md bg-white rounded-2xl p-6 space-y-4 border border-gray-200"
          >
            <h2 id="reject-title" className="text-lg font-extrabold text-gray-900">
              Tolak Pengajuan {rejectTarget.venueName}
            </h2>
            <div className="space-y-1.5">
              <label
                htmlFor="reject-reason"
                className="block text-xs font-bold uppercase text-gray-700"
              >
                Alasan Penolakan (Wajib)
              </label>
              <textarea
                id="reject-reason"
                rows={3}
                value={rejectReason}
                onChange={(e) => setRejectReason(e.target.value)}
                placeholder="Contoh: Foto NPWP buram, mohon unggah ulang dokumen yang terbaca jelas."
                className="w-full p-3 rounded-xl bg-gray-50 border border-gray-300 text-sm text-gray-900"
              />
            </div>
            {rejectError && (
              <p role="alert" className="text-xs font-semibold text-red-700">
                {rejectError}
              </p>
            )}
            <div className="flex flex-wrap justify-end gap-2">
              <button
                type="button"
                onClick={() => {
                  setRejectTarget(null);
                  setRejectReason('');
                  setRejectError('');
                }}
                className="min-h-[44px] px-4 py-2.5 rounded-xl border border-gray-300 text-xs font-bold text-gray-700 hover:bg-gray-100"
              >
                Batal
              </button>
              <button
                type="submit"
                disabled={kybActionId === rejectTarget.id}
                className="min-h-[44px] px-4 py-2.5 rounded-xl bg-gray-900 hover:bg-black disabled:opacity-60 text-white text-xs font-bold"
              >
                {kybActionId === rejectTarget.id ? 'Mengirim...' : 'Kirim Penolakan'}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
