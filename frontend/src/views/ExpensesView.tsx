import React, { useState, useEffect, useCallback } from 'react';
import * as ExpenseService from '../../bindings/farizamart/services/expenseservice';
import {
  OperationalExpense,
  CreateExpenseRequest,
  ExpenseSummary,
  UserSession,
} from '../../bindings/farizamart/models/models';
import {
  Plus,
  Search,
  RefreshCw,
  Trash2,
  AlertCircle,
  Wallet,
  Package,
  User,
} from '../components/Icons';
import { Modal } from '../components/Modal';
import { useToast } from '../components/Toast';

interface ExpensesViewProps {
  currentUser: UserSession | null;
}

const getTodayLocalDate = () => {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
};

export const ExpensesView: React.FC<ExpensesViewProps> = ({ currentUser }) => {
  const isAdmin = currentUser?.role === 'admin';
  const [expenses, setExpenses] = useState<OperationalExpense[]>([]);
  const [summary, setSummary] = useState<ExpenseSummary>({
    total_restock: 0,
    total_operational: 0,
    total_all: 0,
  });
  const [loading, setLoading] = useState(true);

  // Filters
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('');
  const [searchTerm, setSearchTerm] = useState('');

  // Create Modal
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);
  const [formCategory, setFormCategory] = useState<'restock' | 'operational'>('restock');
  const [formDescription, setFormDescription] = useState('');
  const [formAmount, setFormAmount] = useState<number | ''>('');
  const [formDate, setFormDate] = useState(getTodayLocalDate());
  const [submitting, setSubmitting] = useState(false);

  // Delete Modal
  const [expenseToDelete, setExpenseToDelete] = useState<OperationalExpense | null>(null);
  const [isDeleteModalOpen, setIsDeleteModalOpen] = useState(false);

  const { showToast } = useToast();

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const [list, sum] = await Promise.all([
        ExpenseService.GetExpenses(startDate, endDate, selectedCategory, searchTerm),
        ExpenseService.GetExpenseSummary(startDate, endDate),
      ]);
      setExpenses(list || []);
      setSummary(sum || { total_restock: 0, total_operational: 0, total_all: 0 });
    } catch (err: any) {
      showToast(err?.message || 'Gagal memuat catatan pengeluaran', 'danger');
    } finally {
      setLoading(false);
    }
  }, [startDate, endDate, selectedCategory, searchTerm, showToast]);

  useEffect(() => {
    const timer = setTimeout(() => {
      loadData();
    }, 200);
    return () => clearTimeout(timer);
  }, [loadData]);

  const setFilterToday = () => {
    const today = getTodayLocalDate();
    setStartDate(today);
    setEndDate(today);
  };

  const setFilterThisMonth = () => {
    const now = new Date();
    const y = now.getFullYear();
    const m = String(now.getMonth() + 1).padStart(2, '0');
    const lastDay = String(new Date(y, now.getMonth() + 1, 0).getDate()).padStart(2, '0');
    setStartDate(`${y}-${m}-01`);
    setEndDate(`${y}-${m}-${lastDay}`);
  };

  const resetFilters = () => {
    setStartDate('');
    setEndDate('');
    setSelectedCategory('');
    setSearchTerm('');
  };

  const openCreateModal = () => {
    setFormCategory('restock');
    setFormDescription('');
    setFormAmount('');
    setFormDate(getTodayLocalDate());
    setIsCreateModalOpen(true);
  };

  const handleCreateExpense = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!formDescription.trim()) {
      showToast('Keterangan pengeluaran wajib diisi', 'warning');
      return;
    }
    if (!formAmount || Number(formAmount) <= 0) {
      showToast('Nominal harus lebih dari 0', 'warning');
      return;
    }

    setSubmitting(true);
    try {
      const req: CreateExpenseRequest = {
        category: formCategory,
        description: formDescription.trim(),
        amount: Number(formAmount),
        expense_date: formDate || getTodayLocalDate(),
      };
      await ExpenseService.CreateExpense(req);
      showToast('Pengeluaran berhasil dicatat', 'success');
      setIsCreateModalOpen(false);
      loadData();
    } catch (err: any) {
      showToast(err?.message || 'Gagal mencatat pengeluaran', 'danger');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDeleteExpense = async () => {
    if (!expenseToDelete) return;
    setSubmitting(true);
    try {
      await ExpenseService.DeleteExpense(expenseToDelete.id);
      showToast('Catatan pengeluaran berhasil dihapus', 'success');
      setIsDeleteModalOpen(false);
      setExpenseToDelete(null);
      loadData();
    } catch (err: any) {
      showToast(err?.message || 'Gagal menghapus pengeluaran', 'danger');
    } finally {
      setSubmitting(false);
    }
  };

  const formatRupiah = (val: number) => {
    return 'Rp ' + Math.round(val).toLocaleString('id-ID');
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
      {/* Header */}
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
            Biaya Operasional & Restok
          </h2>
          <p style={{ fontSize: '0.82rem', color: 'var(--text-muted)' }}>
            Catat pengeluaran kulakan/restok barang dan biaya operasional rutin toko secara terpisah.
          </p>
        </div>

        <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
          <button className="btn btn-secondary btn-sm" onClick={setFilterToday}>
            Hari Ini
          </button>
          <button className="btn btn-secondary btn-sm" onClick={setFilterThisMonth}>
            Bulan Ini
          </button>
          <button className="btn btn-ghost btn-sm" onClick={resetFilters}>
            Reset
          </button>
          <button className="btn btn-primary" onClick={openCreateModal}>
            <Plus size={18} />
            <span>Catat Pengeluaran</span>
          </button>
        </div>
      </div>

      {/* Summary Cards */}
      <div className="stat-grid">
        <div className="stat-card">
          <div className="stat-icon blue">
            <Package size={24} />
          </div>
          <div>
            <div className="stat-label">Restok / Kulakan Barang</div>
            <div className="stat-value">
              {loading ? '...' : formatRupiah(summary.total_restock)}
            </div>
            <div className="stat-sub">Belanja stok dagangan</div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon amber">
            <Wallet size={24} />
          </div>
          <div>
            <div className="stat-label">Operasional Rutin</div>
            <div className="stat-value">
              {loading ? '...' : formatRupiah(summary.total_operational)}
            </div>
            <div className="stat-sub">Listrik, plastik, gaji, dll.</div>
          </div>
        </div>

        <div className="stat-card">
          <div className="stat-icon purple">
            <Wallet size={24} />
          </div>
          <div>
            <div className="stat-label">Total Pengeluaran</div>
            <div className="stat-value">
              {loading ? '...' : formatRupiah(summary.total_all)}
            </div>
            <div className="stat-sub">
              {startDate || endDate
                ? `${startDate || 'awal'} s/d ${endDate || 'akhir'}`
                : 'Seluruh periode'}
            </div>
          </div>
        </div>
      </div>

      {/* Filter Bar */}
      <div className="card" style={{ padding: '16px 20px' }}>
        <div
          style={{
            display: 'grid',
            gridTemplateColumns:
              'minmax(140px, 1fr) minmax(140px, 1fr) minmax(170px, 1fr) minmax(200px, 2fr) auto',
            gap: '12px',
            alignItems: 'end',
          }}
        >
          <div className="form-group" style={{ marginBottom: 0 }}>
            <label className="form-label">Dari Tanggal</label>
            <input
              type="date"
              className="form-control"
              value={startDate}
              onChange={(e) => setStartDate(e.target.value)}
            />
          </div>

          <div className="form-group" style={{ marginBottom: 0 }}>
            <label className="form-label">Sampai Tanggal</label>
            <input
              type="date"
              className="form-control"
              value={endDate}
              onChange={(e) => setEndDate(e.target.value)}
            />
          </div>

          <div className="form-group" style={{ marginBottom: 0 }}>
            <label className="form-label">Kategori</label>
            <select
              className="form-control"
              value={selectedCategory}
              onChange={(e) => setSelectedCategory(e.target.value)}
            >
              <option value="">Semua Kategori</option>
              <option value="restock">Restok / Kulakan</option>
              <option value="operational">Operasional Rutin</option>
            </select>
          </div>

          <div className="form-group" style={{ marginBottom: 0 }}>
            <label className="form-label">Cari Keterangan</label>
            <div style={{ position: 'relative' }}>
              <span
                style={{
                  position: 'absolute',
                  left: '12px',
                  top: '50%',
                  transform: 'translateY(-50%)',
                  color: 'var(--text-light)',
                  display: 'flex',
                }}
              >
                <Search size={16} />
              </span>
              <input
                type="text"
                className="form-control"
                style={{ paddingLeft: '36px' }}
                placeholder="Cari keterangan pengeluaran..."
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
              />
            </div>
          </div>

          <button className="btn btn-secondary btn-sm" onClick={loadData} title="Muat ulang">
            <RefreshCw size={15} />
          </button>
        </div>
      </div>

      {/* Expenses Table */}
      <div className="table-container">
        <table className="custom-table">
          <thead>
            <tr>
              <th>Tanggal</th>
              <th>Kategori</th>
              <th>Keterangan</th>
              <th>Dicatat Oleh</th>
              <th style={{ textAlign: 'right' }}>Nominal</th>
              {isAdmin && <th style={{ textAlign: 'right' }}>Aksi</th>}
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td
                  colSpan={isAdmin ? 6 : 5}
                  style={{ textAlign: 'center', padding: '40px', color: 'var(--text-muted)' }}
                >
                  Memuat data pengeluaran...
                </td>
              </tr>
            ) : expenses.length === 0 ? (
              <tr>
                <td
                  colSpan={isAdmin ? 6 : 5}
                  style={{ textAlign: 'center', padding: '40px', color: 'var(--text-muted)' }}
                >
                  Belum ada catatan pengeluaran pada filter ini.
                </td>
              </tr>
            ) : (
              expenses.map((exp) => (
                <tr key={exp.id}>
                  <td style={{ fontWeight: 600, whiteSpace: 'nowrap' }}>{exp.expense_date}</td>
                  <td>
                    <span
                      className={`badge ${
                        exp.category === 'restock' ? 'badge-blue' : 'badge-warning'
                      }`}
                    >
                      {exp.category === 'restock' ? 'Restok / Kulakan' : 'Operasional Rutin'}
                    </span>
                  </td>
                  <td style={{ fontWeight: 500 }}>{exp.description}</td>
                  <td>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: '6px', color: 'var(--text-muted)' }}>
                      <User size={14} />
                      {exp.recorded_by_name}
                    </span>
                  </td>
                  <td style={{ textAlign: 'right', fontWeight: 700, color: 'var(--danger)' }}>
                    {formatRupiah(exp.amount)}
                  </td>
                  {isAdmin && (
                    <td style={{ textAlign: 'right' }}>
                      <button
                        className="btn btn-ghost btn-sm"
                        style={{ color: 'var(--danger)' }}
                        onClick={() => {
                          setExpenseToDelete(exp);
                          setIsDeleteModalOpen(true);
                        }}
                        title="Hapus Catatan"
                      >
                        <Trash2 size={15} />
                      </button>
                    </td>
                  )}
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Create Expense Modal */}
      <Modal
        isOpen={isCreateModalOpen}
        onClose={() => !submitting && setIsCreateModalOpen(false)}
        title="Catat Biaya Operasional / Restok"
        footer={
          <>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => setIsCreateModalOpen(false)}
              disabled={submitting}
            >
              Batal
            </button>
            <button
              type="submit"
              form="expense-form"
              className="btn btn-primary"
              disabled={submitting}
            >
              {submitting ? 'Menyimpan...' : 'Simpan Pengeluaran'}
            </button>
          </>
        }
      >
        <form
          id="expense-form"
          onSubmit={handleCreateExpense}
          style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}
        >
          <div className="form-group">
            <label className="form-label">
              Kategori Pengeluaran <span style={{ color: 'var(--danger)' }}>*</span>
            </label>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '10px' }}>
              <button
                type="button"
                onClick={() => setFormCategory('restock')}
                style={{
                  padding: '12px',
                  borderRadius: 'var(--radius-md)',
                  border:
                    formCategory === 'restock'
                      ? '2px solid var(--primary)'
                      : '1px solid var(--border-color)',
                  backgroundColor:
                    formCategory === 'restock' ? 'var(--primary-light, #eff6ff)' : 'transparent',
                  textAlign: 'left',
                  cursor: 'pointer',
                }}
              >
                <div style={{ fontWeight: 700, fontSize: '0.88rem', color: 'var(--text-main)' }}>
                  Restok / Kulakan
                </div>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)', marginTop: '2px' }}>
                  Belanja stok barang dagangan
                </div>
              </button>

              <button
                type="button"
                onClick={() => setFormCategory('operational')}
                style={{
                  padding: '12px',
                  borderRadius: 'var(--radius-md)',
                  border:
                    formCategory === 'operational'
                      ? '2px solid var(--primary)'
                      : '1px solid var(--border-color)',
                  backgroundColor:
                    formCategory === 'operational'
                      ? 'var(--primary-light, #eff6ff)'
                      : 'transparent',
                  textAlign: 'left',
                  cursor: 'pointer',
                }}
              >
                <div style={{ fontWeight: 700, fontSize: '0.88rem', color: 'var(--text-main)' }}>
                  Operasional Rutin
                </div>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)', marginTop: '2px' }}>
                  Listrik, plastik, gaji, sewa, dll.
                </div>
              </button>
            </div>
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '14px' }}>
            <div className="form-group">
              <label className="form-label" htmlFor="exp-date">
                Tanggal <span style={{ color: 'var(--danger)' }}>*</span>
              </label>
              <input
                id="exp-date"
                type="date"
                className="form-control"
                value={formDate}
                onChange={(e) => setFormDate(e.target.value)}
                required
              />
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="exp-amount">
                Nominal (Rp) <span style={{ color: 'var(--danger)' }}>*</span>
              </label>
              <input
                id="exp-amount"
                type="number"
                min="1"
                className="form-control"
                placeholder="150000"
                value={formAmount}
                onChange={(e) => setFormAmount(e.target.value ? Number(e.target.value) : '')}
                required
              />
            </div>
          </div>

          <div className="form-group">
            <label className="form-label" htmlFor="exp-desc">
              Keterangan <span style={{ color: 'var(--danger)' }}>*</span>
            </label>
            <input
              id="exp-desc"
              type="text"
              className="form-control"
              placeholder={
                formCategory === 'restock'
                  ? 'Contoh: Kulakan Indomie 5 dus & minyak goreng'
                  : 'Contoh: Beli kantong plastik kresek & token listrik'
              }
              value={formDescription}
              onChange={(e) => setFormDescription(e.target.value)}
              required
            />
          </div>
        </form>
      </Modal>

      {/* Delete Confirmation Modal */}
      <Modal
        isOpen={isDeleteModalOpen}
        onClose={() => !submitting && setIsDeleteModalOpen(false)}
        title="Hapus Catatan Pengeluaran"
        footer={
          <>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => setIsDeleteModalOpen(false)}
              disabled={submitting}
            >
              Batal
            </button>
            <button
              type="button"
              className="btn btn-danger"
              onClick={handleDeleteExpense}
              disabled={submitting}
            >
              {submitting ? 'Menghapus...' : 'Ya, Hapus'}
            </button>
          </>
        }
      >
        <div style={{ display: 'flex', gap: '14px', alignItems: 'flex-start' }}>
          <div style={{ color: 'var(--danger)', marginTop: '2px' }}>
            <AlertCircle size={24} />
          </div>
          <div>
            <p style={{ fontWeight: 600, color: 'var(--text-main)', marginBottom: '6px' }}>
              Hapus catatan "{expenseToDelete?.description}"?
            </p>
            <p style={{ fontSize: '0.85rem', color: 'var(--text-muted)' }}>
              Nominal {expenseToDelete ? formatRupiah(expenseToDelete.amount) : ''} pada tanggal{' '}
              {expenseToDelete?.expense_date} akan dihapus permanen dari laporan.
            </p>
          </div>
        </div>
      </Modal>
    </div>
  );
};
