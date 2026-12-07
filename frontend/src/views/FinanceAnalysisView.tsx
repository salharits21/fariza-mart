import React, { useState, useEffect, useCallback } from 'react';
import * as FinanceService from '../../bindings/farizamart/services/financeservice';
import { FinancialAnalysisData } from '../../bindings/farizamart/models/models';
import {
  TrendingUp,
  Wallet,
  Package,
  PackageMinus,
  RefreshCw,
  BarChart3,
  Calendar,
  Download,
} from '../components/Icons';
import { useToast } from '../components/Toast';

const formatLocalDate = (d: Date) => {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
};

const getThisMonthRange = () => {
  const now = new Date();
  const start = new Date(now.getFullYear(), now.getMonth(), 1);
  return { start: formatLocalDate(start), end: formatLocalDate(now) };
};

export const FinanceAnalysisView: React.FC = () => {
  const initial = getThisMonthRange();
  const [startDate, setStartDate] = useState(initial.start);
  const [endDate, setEndDate] = useState(initial.end);
  const [data, setData] = useState<FinancialAnalysisData | null>(null);
  const [loading, setLoading] = useState(true);
  const [downloading, setDownloading] = useState(false);
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null);

  const { showToast } = useToast();

  const loadAnalysis = useCallback(async () => {
    if (!startDate || !endDate) return;
    setLoading(true);
    try {
      const res = await FinanceService.GetFinancialAnalysis(startDate, endDate);
      setData(res);
    } catch (err: any) {
      showToast(err?.message || 'Gagal memuat analisis keuangan', 'danger');
    } finally {
      setLoading(false);
    }
  }, [startDate, endDate, showToast]);

  useEffect(() => {
    loadAnalysis();
  }, [loadAnalysis]);

  const handleDownloadExcel = async () => {
    if (!startDate || !endDate) {
      showToast('Pilih periode tanggal terlebih dahulu', 'warning');
      return;
    }
    setDownloading(true);
    try {
      const base64OrRaw = await FinanceService.GenerateMonthlyExcelReport(startDate, endDate);
      if (!base64OrRaw) {
        throw new Error('Data laporan kosong');
      }

      let blob: Blob;
      try {
        const binaryStr = atob(base64OrRaw);
        const len = binaryStr.length;
        const bytes = new Uint8Array(len);
        for (let i = 0; i < len; i++) {
          bytes[i] = binaryStr.charCodeAt(i);
        }
        blob = new Blob([bytes], {
          type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        });
      } catch {
        const bytes = new Uint8Array(base64OrRaw.length);
        for (let i = 0; i < base64OrRaw.length; i++) {
          bytes[i] = base64OrRaw.charCodeAt(i);
        }
        blob = new Blob([bytes], {
          type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        });
      }

      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = `Laporan-Keuangan-FarizaMart-${startDate}_${endDate}.xlsx`;
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      URL.revokeObjectURL(url);

      showToast('Laporan Excel berhasil diunduh!', 'success');
    } catch (err: any) {
      showToast(err?.message || 'Gagal membuat laporan Excel', 'danger');
    } finally {
      setDownloading(false);
    }
  };

  const applyLast7Days = () => {
    const end = new Date();
    const start = new Date();
    start.setDate(end.getDate() - 6);
    setStartDate(formatLocalDate(start));
    setEndDate(formatLocalDate(end));
  };

  const applyThisMonth = () => {
    const range = getThisMonthRange();
    setStartDate(range.start);
    setEndDate(range.end);
  };

  const applyLastMonth = () => {
    const now = new Date();
    const start = new Date(now.getFullYear(), now.getMonth() - 1, 1);
    const end = new Date(now.getFullYear(), now.getMonth(), 0);
    setStartDate(formatLocalDate(start));
    setEndDate(formatLocalDate(end));
  };

  const applyThisYear = () => {
    const now = new Date();
    const start = new Date(now.getFullYear(), 0, 1);
    setStartDate(formatLocalDate(start));
    setEndDate(formatLocalDate(now));
  };

  const formatRupiah = (val: number) => {
    return 'Rp ' + Math.round(val).toLocaleString('id-ID');
  };

  const trend = data?.daily_trend || [];
  const maxTrendVal = Math.max(
    ...trend.map((t) => Math.max(t.revenue, t.total_expense)),
    1000
  );
  const activeTrend = trend.filter((t) => t.revenue > 0 || t.total_expense > 0);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
      {/* Header & Presets */}
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          flexWrap: 'wrap',
          gap: '16px',
        }}
      >
        <div>
          <h2 style={{ fontSize: '1.35rem', fontWeight: 700, color: 'var(--text-main)' }}>
            Analisis Keuangan Toko
          </h2>
          <p style={{ fontSize: '0.82rem', color: 'var(--text-muted)' }}>
            Ringkasan omzet, pengeluaran restok & operasional, arus cash bersih, serta komposisi penjualan (Khusus Admin).
          </p>
        </div>

        <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
          <button className="btn btn-secondary btn-sm" onClick={applyLast7Days}>
            7 Hari Terakhir
          </button>
          <button className="btn btn-secondary btn-sm" onClick={applyThisMonth}>
            Bulan Ini
          </button>
          <button className="btn btn-secondary btn-sm" onClick={applyLastMonth}>
            Bulan Lalu
          </button>
          <button className="btn btn-secondary btn-sm" onClick={applyThisYear}>
            Tahun Ini
          </button>
          <button
            className="btn btn-primary btn-sm"
            onClick={handleDownloadExcel}
            disabled={downloading || loading}
            title="Unduh laporan Excel (Ringkasan Finansial + Riwayat & Saldo)"
          >
            <Download size={15} />
            <span>{downloading ? 'Menyiapkan Excel...' : 'Unduh Laporan Excel'}</span>
          </button>
          <button className="btn btn-primary btn-sm" onClick={loadAnalysis} disabled={loading}>
            <RefreshCw size={15} className={loading ? 'spinning' : ''} />
            <span>Refresh</span>
          </button>
        </div>
      </div>

      {/* Date Range Bar */}
      <div className="card" style={{ padding: '14px 20px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: '14px', flexWrap: 'wrap' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <Calendar size={17} color="var(--primary)" />
            <span style={{ fontSize: '0.85rem', fontWeight: 600 }}>Periode Analisis:</span>
          </div>
          <input
            type="date"
            className="form-control"
            style={{ width: 'auto' }}
            value={startDate}
            onChange={(e) => setStartDate(e.target.value)}
          />
          <span style={{ color: 'var(--text-muted)', fontSize: '0.85rem' }}>s/d</span>
          <input
            type="date"
            className="form-control"
            style={{ width: 'auto' }}
            value={endDate}
            onChange={(e) => setEndDate(e.target.value)}
          />
        </div>
      </div>

      {/* KPI Cards */}
      <div className="stat-grid">
        <div className="stat-card">
          <div className="stat-icon blue">
            <TrendingUp size={24} />
          </div>
          <div>
            <div className="stat-label">Total Omzet</div>
            <div className="stat-value">
              {loading ? '...' : formatRupiah(data?.total_revenue || 0)}
            </div>
            <div className="stat-sub">
              {data?.total_transactions || 0} transaksi • Rata-rata{' '}
              {formatRupiah(data?.average_transaction || 0)}
            </div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon amber">
            <Wallet size={24} />
          </div>
          <div>
            <div className="stat-label">Total Pengeluaran</div>
            <div className="stat-value" style={{ color: 'var(--danger)' }}>
              {loading ? '...' : formatRupiah(data?.total_expenses || 0)}
            </div>
            <div className="stat-sub">
              Restok {formatRupiah(data?.total_restock_expense || 0)} • Ops{' '}
              {formatRupiah(data?.total_operational_expense || 0)}
            </div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon blue">
            <Wallet size={24} />
          </div>
          <div>
            <div className="stat-label">Saldo Cash Bulanan</div>
            <div
              className="stat-value"
              style={{ color: (data?.cash_balance || 0) < 0 ? 'var(--danger)' : 'var(--text-main)' }}
            >
              {loading ? '...' : formatRupiah(data?.cash_balance || 0)}
            </div>
            <div className="stat-sub">Bulan laporan; dikurangi operasional & restok</div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon green">
            <Wallet size={24} />
          </div>
          <div>
            <div className="stat-label">Saldo QRIS Bulanan</div>
            <div className="stat-value">
              {loading ? '...' : formatRupiah(data?.qris_balance || 0)}
            </div>
            <div className="stat-sub">Direset pada awal setiap bulan</div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon purple">
            <Wallet size={24} />
          </div>
          <div>
            <div className="stat-label">Saldo Kumulatif Cash + QRIS</div>
            <div
              className="stat-value"
              style={{ color: (data?.total_balance || 0) < 0 ? 'var(--danger)' : 'var(--text-main)' }}
            >
              {loading ? '...' : formatRupiah(data?.total_balance || 0)}
            </div>
            <div className="stat-sub">Saldo bulanan gabungan</div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon green">
            <BarChart3 size={24} />
          </div>
          <div>
            <div className="stat-label">Arus Cash Bersih</div>
            <div
              className="stat-value"
              style={{
                color: (data?.net_cash_flow || 0) < 0 ? 'var(--danger)' : 'var(--success)',
              }}
            >
              {loading ? '...' : formatRupiah(data?.net_cash_flow || 0)}
            </div>
            <div className="stat-sub">
              Rasio bersih: {(data?.net_margin_pct || 0).toFixed(1)}% dari omzet
            </div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon purple">
            <PackageMinus size={24} />
          </div>
          <div>
            <div className="stat-label">Pengambilan Stok (Non-Jual)</div>
            <div className="stat-value">
              {loading ? '...' : formatRupiah(data?.withdrawal_value || 0)}
            </div>
            <div className="stat-sub">
              {data?.withdrawal_qty || 0} item diambil owner/staf (estimasi harga jual)
            </div>
          </div>
        </div>
      </div>

      {/* Daily Cash Flow Chart */}
      <div className="card">
        <div className="card-header" style={{ display: 'flex', justifyContent: 'space-between', flexWrap: 'wrap', gap: '12px' }}>
          <div>
            <h3 className="card-title">Tren Omzet vs Pengeluaran Harian</h3>
            <p style={{ fontSize: '0.78rem', color: 'var(--text-muted)' }}>
              Perbandingan pemasukan penjualan dan total pengeluaran per hari pada periode terpilih
            </p>
          </div>
          <div style={{ display: 'flex', gap: '14px', alignItems: 'center', fontSize: '0.78rem' }}>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: '6px' }}>
              <span style={{ width: '10px', height: '10px', borderRadius: '2px', backgroundColor: 'var(--primary)' }} />
              Omzet
            </span>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: '6px' }}>
              <span style={{ width: '10px', height: '10px', borderRadius: '2px', backgroundColor: 'var(--danger)' }} />
              Pengeluaran
            </span>
          </div>
        </div>

        {trend.length === 0 ? (
          <div style={{ height: '200px', display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--text-light)' }}>
            Tidak ada data pada periode ini
          </div>
        ) : (
          <div style={{ position: 'relative', marginTop: '12px' }}>
            <div
              style={{
                height: '220px',
                display: 'flex',
                alignItems: 'flex-end',
                gap: trend.length > 45 ? '2px' : '6px',
                paddingBottom: '26px',
                borderBottom: '1px solid var(--border-color)',
                overflowX: 'auto',
              }}
            >
              {trend.map((day, idx) => {
                const revH = Math.max((day.revenue / maxTrendVal) * 180, day.revenue > 0 ? 4 : 0);
                const expH = Math.max(
                  (day.total_expense / maxTrendVal) * 180,
                  day.total_expense > 0 ? 4 : 0
                );
                const isHovered = hoveredIdx === idx;
                return (
                  <div
                    key={day.date}
                    onMouseEnter={() => setHoveredIdx(idx)}
                    onMouseLeave={() => setHoveredIdx(null)}
                    style={{
                      flex: 1,
                      minWidth: trend.length > 35 ? '10px' : '18px',
                      height: '100%',
                      display: 'flex',
                      flexDirection: 'column',
                      justifyContent: 'flex-end',
                      alignItems: 'center',
                      position: 'relative',
                      cursor: 'pointer',
                    }}
                  >
                    {isHovered && (
                      <div
                        style={{
                          position: 'absolute',
                          bottom: '100%',
                          left: '50%',
                          transform: 'translateX(-50%)',
                          backgroundColor: '#1e293b',
                          color: '#fff',
                          padding: '6px 10px',
                          borderRadius: '6px',
                          fontSize: '0.72rem',
                          whiteSpace: 'nowrap',
                          zIndex: 20,
                          pointerEvents: 'none',
                          boxShadow: '0 4px 12px rgba(0,0,0,0.2)',
                        }}
                      >
                        <div style={{ fontWeight: 700, marginBottom: '2px' }}>{day.date}</div>
                        <div>Omzet: {formatRupiah(day.revenue)}</div>
                        <div>Keluar: {formatRupiah(day.total_expense)}</div>
                        <div style={{ borderTop: '1px solid rgba(255,255,255,0.2)', marginTop: '2px', paddingTop: '2px' }}>
                          Bersih: {formatRupiah(day.net_cash_flow)}
                        </div>
                      </div>
                    )}

                    <div
                      style={{
                        display: 'flex',
                        alignItems: 'flex-end',
                        gap: '2px',
                        width: '100%',
                        justifyContent: 'center',
                      }}
                    >
                      <div
                        style={{
                          width: '45%',
                          maxWidth: '14px',
                          height: `${revH}px`,
                          backgroundColor: isHovered ? '#1d4ed8' : 'var(--primary)',
                          borderRadius: '3px 3px 0 0',
                          transition: 'height 0.2s ease',
                        }}
                      />
                      <div
                        style={{
                          width: '45%',
                          maxWidth: '14px',
                          height: `${expH}px`,
                          backgroundColor: isHovered ? '#b91c1c' : 'var(--danger)',
                          borderRadius: '3px 3px 0 0',
                          transition: 'height 0.2s ease',
                        }}
                      />
                    </div>

                    {(trend.length <= 16 || idx % Math.ceil(trend.length / 12) === 0) && (
                      <span
                        style={{
                          position: 'absolute',
                          bottom: '-22px',
                          fontSize: '0.68rem',
                          color: 'var(--text-muted)',
                          whiteSpace: 'nowrap',
                        }}
                      >
                        {day.date.slice(5)}
                      </span>
                    )}
                  </div>
                );
              })}
            </div>
          </div>
        )}
      </div>

      {/* Breakdown Row: Payment Method & Category Sales */}
      <div
        style={{
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fit, minmax(320px, 1fr))',
          gap: '20px',
        }}
      >
        {/* Payment Method Breakdown */}
        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Komposisi Metode Pembayaran</h3>
            <p style={{ fontSize: '0.78rem', color: 'var(--text-muted)' }}>
              Distribusi omzet berdasarkan metode bayar
            </p>
          </div>
          {!data?.payment_breakdown || data.payment_breakdown.length === 0 ? (
            <p style={{ color: 'var(--text-muted)', fontSize: '0.85rem', padding: '16px 0' }}>
              Belum ada transaksi pada periode ini.
            </p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: '12px', marginTop: '8px' }}>
              {data.payment_breakdown.map((pb) => (
                <div key={pb.method}>
                  <div
                    style={{
                      display: 'flex',
                      justifyContent: 'space-between',
                      fontSize: '0.85rem',
                      marginBottom: '4px',
                    }}
                  >
                    <span style={{ fontWeight: 600 }}>
                      {pb.method}{' '}
                      <span style={{ color: 'var(--text-muted)', fontWeight: 400 }}>
                        ({pb.count} trx)
                      </span>
                    </span>
                    <span style={{ fontWeight: 700 }}>
                      {formatRupiah(pb.total_amount)} ({pb.percentage.toFixed(1)}%)
                    </span>
                  </div>
                  <div
                    style={{
                      height: '8px',
                      backgroundColor: 'var(--bg-subtle)',
                      borderRadius: '999px',
                      overflow: 'hidden',
                    }}
                  >
                    <div
                      style={{
                        width: `${Math.min(pb.percentage, 100)}%`,
                        height: '100%',
                        backgroundColor: 'var(--primary)',
                        borderRadius: '999px',
                      }}
                    />
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Category Sales Breakdown */}
        <div className="card">
          <div className="card-header">
            <h3 className="card-title" style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
              <Package size={18} color="var(--primary)" />
              <span>Penjualan per Kategori Produk</span>
            </h3>
            <p style={{ fontSize: '0.78rem', color: 'var(--text-muted)' }}>
              Kontribusi omzet masing-masing kategori barang
            </p>
          </div>
          {!data?.category_breakdown || data.category_breakdown.length === 0 ? (
            <p style={{ color: 'var(--text-muted)', fontSize: '0.85rem', padding: '16px 0' }}>
              Belum ada penjualan item pada periode ini.
            </p>
          ) : (
            <div className="table-container" style={{ marginTop: '8px' }}>
              <table className="custom-table">
                <thead>
                  <tr>
                    <th>Kategori</th>
                    <th style={{ textAlign: 'center' }}>Qty</th>
                    <th style={{ textAlign: 'right' }}>Omzet</th>
                    <th style={{ textAlign: 'right' }}>Porsi</th>
                  </tr>
                </thead>
                <tbody>
                  {data.category_breakdown.map((cb) => (
                    <tr key={cb.category}>
                      <td style={{ fontWeight: 600 }}>{cb.category}</td>
                      <td style={{ textAlign: 'center' }}>{cb.total_qty}</td>
                      <td style={{ textAlign: 'right', fontWeight: 600 }}>
                        {formatRupiah(cb.total_amount)}
                      </td>
                      <td style={{ textAlign: 'right', color: 'var(--text-muted)' }}>
                        {cb.percentage.toFixed(1)}%
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>

      {/* Active Days Ledger */}
      <div className="card">
        <div className="card-header">
          <h3 className="card-title">Ringkasan Arus Cash Harian (Hari Aktif)</h3>
          <p style={{ fontSize: '0.78rem', color: 'var(--text-muted)' }}>
            Rincian tanggal yang memiliki transaksi atau catatan pengeluaran
          </p>
        </div>
        <div className="table-container">
          <table className="custom-table">
            <thead>
              <tr>
                <th>Tanggal</th>
                <th style={{ textAlign: 'right' }}>Omzet</th>
                <th style={{ textAlign: 'right' }}>Restok</th>
                <th style={{ textAlign: 'right' }}>Operasional</th>
                <th style={{ textAlign: 'right' }}>Arus Cash Bersih</th>
              </tr>
            </thead>
            <tbody>
              {activeTrend.length === 0 ? (
                <tr>
                  <td colSpan={5} style={{ textAlign: 'center', padding: '24px', color: 'var(--text-muted)' }}>
                    Belum ada aktivitas keuangan pada periode ini.
                  </td>
                </tr>
              ) : (
                activeTrend.map((day) => (
                  <tr key={day.date}>
                    <td style={{ fontWeight: 600 }}>{day.date}</td>
                    <td style={{ textAlign: 'right', color: 'var(--primary)', fontWeight: 600 }}>
                      {formatRupiah(day.revenue)}
                    </td>
                    <td style={{ textAlign: 'right', color: 'var(--text-muted)' }}>
                      {formatRupiah(day.restock_expense)}
                    </td>
                    <td style={{ textAlign: 'right', color: 'var(--text-muted)' }}>
                      {formatRupiah(day.operational_expense)}
                    </td>
                    <td
                      style={{
                        textAlign: 'right',
                        fontWeight: 700,
                        color: day.net_cash_flow < 0 ? 'var(--danger)' : 'var(--success)',
                      }}
                    >
                      {formatRupiah(day.net_cash_flow)}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
};
