import React, { useEffect, useState, useRef, useMemo } from 'react';
import * as ProductService from '../../bindings/farizamart/services/productservice';
import { Product, ImportProductsResult } from '../../bindings/farizamart/models/models';
import { Plus, Search, Edit, Trash2, RefreshCw, AlertCircle, Download, Upload } from '../components/Icons';
import { Modal } from '../components/Modal';
import { useToast } from '../components/Toast';

type ProductSortKey = 'id' | 'name' | 'category' | 'sell_price' | 'stock' | 'unit' | 'is_active';

export const ProductsView: React.FC = () => {
  const [products, setProducts] = useState<Product[]>([]);
  const [categories, setCategories] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);

  // Sorting
  const [sortKey, setSortKey] = useState<ProductSortKey>('name');
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('asc');

  // Filters
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedCategory, setSelectedCategory] = useState('');
  const [selectedStatus, setSelectedStatus] = useState('active');

  // Modals state
  const [isFormModalOpen, setIsFormModalOpen] = useState(false);
  const [isDeleteModalOpen, setIsDeleteModalOpen] = useState(false);
  const [editingProduct, setEditingProduct] = useState<Product | null>(null);
  const [productToDelete, setProductToDelete] = useState<Product | null>(null);

  // Form fields
  const [formName, setFormName] = useState('');
  const [formCategory, setFormCategory] = useState('');
  const [formSellPrice, setFormSellPrice] = useState<number | ''>('');
  const [formStock, setFormStock] = useState<number | ''>('');
  const [formUnit, setFormUnit] = useState('pcs');
  const [formIsActive, setFormIsActive] = useState(true);
  const [submitting, setSubmitting] = useState(false);

  // Export / Import state
  const [exporting, setExporting] = useState(false);
  const [importing, setImporting] = useState(false);
  const [isImportModalOpen, setIsImportModalOpen] = useState(false);
  const [updateExistingOnImport, setUpdateExistingOnImport] = useState(false);
  const [importResult, setImportResult] = useState<ImportProductsResult | null>(null);
  const [isImportResultModalOpen, setIsImportResultModalOpen] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  const { showToast } = useToast();

  const loadData = async () => {
    setLoading(true);
    try {
      const [prods, cats] = await Promise.all([
        ProductService.GetProducts(searchTerm, selectedCategory, selectedStatus),
        ProductService.GetCategories(),
      ]);
      setProducts(prods || []);
      setCategories(cats || []);
    } catch (err: any) {
      showToast(err?.message || 'Gagal memuat produk', 'danger');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    const delayDebounce = setTimeout(() => {
      loadData();
    }, 250);
    return () => clearTimeout(delayDebounce);
  }, [searchTerm, selectedCategory, selectedStatus]);

  const openCreateModal = () => {
    setEditingProduct(null);
    setFormName('');
    setFormCategory('');
    setFormSellPrice('');
    setFormStock('');
    setFormUnit('pcs');
    setFormIsActive(true);
    setIsFormModalOpen(true);
  };

  const openEditModal = (prod: Product) => {
    setEditingProduct(prod);
    setFormName(prod.name);
    setFormCategory(prod.category || '');
    setFormSellPrice(prod.sell_price);
    setFormStock(prod.stock);
    setFormUnit(prod.unit || 'pcs');
    setFormIsActive(prod.is_active);
    setIsFormModalOpen(true);
  };

  const handleSaveProduct = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!formName.trim()) {
      showToast('Nama produk wajib diisi', 'warning');
      return;
    }
    if (!formSellPrice || Number(formSellPrice) <= 0) {
      showToast('Harga jual harus lebih dari 0', 'warning');
      return;
    }
    if (formStock === '' || Number(formStock) < 0) {
      showToast('Stok tidak boleh negatif', 'warning');
      return;
    }

    setSubmitting(true);
    try {
      const payload: Product = {
        id: editingProduct ? editingProduct.id : 0,
        name: formName.trim(),
        category: formCategory.trim(),
        sell_price: Number(formSellPrice),
        stock: Number(formStock),
        unit: formUnit.trim() || 'pcs',
        is_active: formIsActive,
        created_at: editingProduct ? editingProduct.created_at : '',
        updated_at: '',
      };

      if (editingProduct) {
        await ProductService.UpdateProduct(payload);
        showToast(`Produk "${payload.name}" berhasil diperbarui`, 'success');
      } else {
        await ProductService.CreateProduct(payload);
        showToast(`Produk "${payload.name}" berhasil ditambahkan`, 'success');
      }

      setIsFormModalOpen(false);
      loadData();
    } catch (err: any) {
      showToast(err?.message || 'Gagal menyimpan produk', 'danger');
    } finally {
      setSubmitting(false);
    }
  };

  const handleDeleteProduct = async () => {
    if (!productToDelete) return;
    setSubmitting(true);
    try {
      await ProductService.DeleteProduct(productToDelete.id);
      showToast(`Produk "${productToDelete.name}" telah dinonaktifkan`, 'success');
      setIsDeleteModalOpen(false);
      setProductToDelete(null);
      loadData();
    } catch (err: any) {
      showToast(err?.message || 'Gagal menghapus produk', 'danger');
    } finally {
      setSubmitting(false);
    }
  };

  const formatRupiah = (val: number) => {
    return 'Rp ' + Math.round(val).toLocaleString('id-ID');
  };

  const handleSort = (key: ProductSortKey) => {
    if (sortKey === key) {
      setSortDir((prev) => (prev === 'asc' ? 'desc' : 'asc'));
    } else {
      setSortKey(key);
      setSortDir('asc');
    }
  };

  const sortedProducts = useMemo(() => {
    const copy = [...products];
    copy.sort((a, b) => {
      let cmp = 0;
      switch (sortKey) {
        case 'id':
          cmp = a.id - b.id;
          break;
        case 'name':
          cmp = a.name.localeCompare(b.name, 'id-ID', { sensitivity: 'base' });
          break;
        case 'category':
          cmp = (a.category || 'Umum').localeCompare(b.category || 'Umum', 'id-ID', {
            sensitivity: 'base',
          });
          break;
        case 'sell_price':
          cmp = a.sell_price - b.sell_price;
          break;
        case 'stock':
          cmp = a.stock - b.stock;
          break;
        case 'unit':
          cmp = (a.unit || 'pcs').localeCompare(b.unit || 'pcs', 'id-ID', {
            sensitivity: 'base',
          });
          break;
        case 'is_active':
          cmp = Number(a.is_active) - Number(b.is_active);
          break;
      }
      return sortDir === 'asc' ? cmp : -cmp;
    });
    return copy;
  }, [products, sortKey, sortDir]);

  const renderSortIcon = (key: ProductSortKey) => {
    if (sortKey !== key) {
      return <span style={{ opacity: 0.35, marginLeft: '4px', fontSize: '0.72rem' }}>⇅</span>;
    }
    return (
      <span style={{ color: 'var(--primary)', marginLeft: '4px', fontSize: '0.72rem' }}>
        {sortDir === 'asc' ? '▲' : '▼'}
      </span>
    );
  };

  const downloadCSVFile = (csvContent: string, filename: string) => {
    const blob = new Blob([new TextEncoder().encode(csvContent)], {
      type: 'text/csv;charset=utf-8',
    });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    URL.revokeObjectURL(url);
  };

  const handleExportProducts = async () => {
    if (exporting) return;
    setExporting(true);
    try {
      const csv = await ProductService.ExportProductsCSV(searchTerm, selectedCategory, selectedStatus);
      if (!csv) throw new Error('Data produk kosong');
      const today = new Date().toISOString().slice(0, 10);
      downloadCSVFile(csv, `Menu-Produk-${today}.csv`);
      showToast('Ekspor menu (CSV) berhasil diunduh!', 'success');
    } catch (err: any) {
      showToast(err?.message || 'Gagal mengekspor menu', 'danger');
    } finally {
      setExporting(false);
    }
  };

  const handleDownloadTemplate = () => {
    const sample =
      '\ufeffNama Produk;Kategori;Harga Jual;Stok;Satuan;Status\r\n' +
      'Indomie Goreng;Makanan;3500;50;pcs;Aktif\r\n' +
      'Teh Pucuk Harum 350ml;Minuman;4000;30;botol;Aktif\r\n';
    downloadCSVFile(sample, 'Template-Impor-Menu.csv');
  };

  const handleImportFile = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file || importing) return;

    if (file.size > 10 * 1024 * 1024) {
      showToast('Ukuran file maksimal 10MB', 'warning');
      return;
    }

    setImporting(true);
    try {
      const text = await file.text();
      const result = await ProductService.ImportProductsCSV(text, updateExistingOnImport);
      setImportResult(result);
      setIsImportModalOpen(false);
      setIsImportResultModalOpen(true);
      loadData();
    } catch (err: any) {
      showToast(err?.message || 'Gagal mengimpor menu', 'danger');
    } finally {
      setImporting(false);
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
      {/* Header & Controls */}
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
            Katalog & Manajemen Produk
          </h2>
          <p style={{ fontSize: '0.82rem', color: 'var(--text-muted)' }}>
            Kelola inventaris barang toko Fariza Mart, harga jual, dan persediaan stok.
          </p>
        </div>

        <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
          <button
            className="btn btn-secondary"
            onClick={handleExportProducts}
            disabled={loading || exporting || importing}
            title="Ekspor daftar menu/produk saat ini ke file CSV"
          >
            <Download size={16} />
            <span>{exporting ? 'Mengekspor...' : 'Ekspor Menu (CSV)'}</span>
          </button>
          <button
            className="btn btn-secondary"
            onClick={() => setIsImportModalOpen(true)}
            disabled={loading || exporting || importing}
            title="Impor daftar menu/produk dari file CSV"
          >
            <Upload size={16} />
            <span>Impor Menu (CSV)</span>
          </button>
          <button className="btn btn-primary" onClick={openCreateModal}>
            <Plus size={18} />
            <span>Tambah Produk Baru</span>
          </button>
          <input
            ref={fileInputRef}
            type="file"
            accept=".csv,text/csv"
            style={{ display: 'none' }}
            onChange={handleImportFile}
          />
        </div>
      </div>

      {/* Filter and Search Bar */}
      <div className="card" style={{ padding: '16px 20px' }}>
        <div
          style={{
            display: 'grid',
            gridTemplateColumns: 'minmax(220px, 2fr) minmax(160px, 1fr) minmax(140px, 1fr) auto',
            gap: '14px',
            alignItems: 'center',
          }}
        >
          {/* Search Box */}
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
              <Search size={17} />
            </span>
            <input
              className="form-control"
              style={{ paddingLeft: '38px' }}
              type="text"
              placeholder="Cari nama produk..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
            />
          </div>

          {/* Category Filter */}
          <div>
            <select
              className="form-control"
              value={selectedCategory}
              onChange={(e) => setSelectedCategory(e.target.value)}
            >
              <option value="">Semua Kategori</option>
              {categories.map((c) => (
                <option key={c} value={c}>
                  {c}
                </option>
              ))}
            </select>
          </div>

          {/* Status Filter */}
          <div>
            <select
              className="form-control"
              value={selectedStatus}
              onChange={(e) => setSelectedStatus(e.target.value)}
            >
              <option value="">Semua Status</option>
              <option value="active">Aktif Saja</option>
              <option value="inactive">Nonaktif</option>
            </select>
          </div>

          {/* Refresh Button */}
          <button className="btn btn-secondary btn-sm" onClick={loadData} title="Muat ulang">
            <RefreshCw size={15} />
          </button>
        </div>
      </div>

      {/* Product Table */}
      <div className="table-container">
        <table className="custom-table">
          <thead>
            <tr>
              <th
                style={{ width: '68px', cursor: 'pointer', userSelect: 'none', whiteSpace: 'nowrap' }}
                onClick={() => handleSort('id')}
                title="Urutkan berdasarkan ID"
              >
                ID{renderSortIcon('id')}
              </th>
              <th
                style={{ cursor: 'pointer', userSelect: 'none', whiteSpace: 'nowrap' }}
                onClick={() => handleSort('name')}
                title="Urutkan berdasarkan Nama Produk"
              >
                Nama Produk{renderSortIcon('name')}
              </th>
              <th
                style={{ cursor: 'pointer', userSelect: 'none', whiteSpace: 'nowrap' }}
                onClick={() => handleSort('category')}
                title="Urutkan berdasarkan Kategori"
              >
                Kategori{renderSortIcon('category')}
              </th>
              <th
                style={{ cursor: 'pointer', userSelect: 'none', whiteSpace: 'nowrap' }}
                onClick={() => handleSort('sell_price')}
                title="Urutkan berdasarkan Harga Jual"
              >
                Harga Jual{renderSortIcon('sell_price')}
              </th>
              <th
                style={{ cursor: 'pointer', userSelect: 'none', whiteSpace: 'nowrap' }}
                onClick={() => handleSort('stock')}
                title="Urutkan berdasarkan Stok"
              >
                Stok{renderSortIcon('stock')}
              </th>
              <th
                style={{ cursor: 'pointer', userSelect: 'none', whiteSpace: 'nowrap' }}
                onClick={() => handleSort('unit')}
                title="Urutkan berdasarkan Satuan"
              >
                Satuan{renderSortIcon('unit')}
              </th>
              <th
                style={{ cursor: 'pointer', userSelect: 'none', whiteSpace: 'nowrap' }}
                onClick={() => handleSort('is_active')}
                title="Urutkan berdasarkan Status"
              >
                Status{renderSortIcon('is_active')}
              </th>
              <th style={{ textAlign: 'right' }}>Aksi</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr>
                <td colSpan={8} style={{ textAlign: 'center', padding: '40px', color: 'var(--text-muted)' }}>
                  Memuat data produk...
                </td>
              </tr>
            ) : sortedProducts.length === 0 ? (
              <tr>
                <td colSpan={8} style={{ textAlign: 'center', padding: '40px', color: 'var(--text-muted)' }}>
                  Tidak ada produk yang cocok dengan pencarian / filter.
                </td>
              </tr>
            ) : (
              sortedProducts.map((p) => {
                const isLowStock = p.stock <= 10;
                return (
                  <tr key={p.id}>
                    <td style={{ color: 'var(--text-light)', fontWeight: 600 }}>#{p.id}</td>
                    <td style={{ fontWeight: 600 }}>{p.name}</td>
                    <td>
                      <span className="badge badge-gray">{p.category || 'Umum'}</span>
                    </td>
                    <td style={{ fontWeight: 600, color: 'var(--primary)' }}>
                      {formatRupiah(p.sell_price)}
                    </td>
                    <td>
                      <span
                        className={`badge ${
                          p.stock === 0
                            ? 'badge-danger'
                            : isLowStock
                            ? 'badge-warning'
                            : 'badge-success'
                        }`}
                      >
                        {p.stock === 0 ? 'Habis (0)' : `${p.stock} ${isLowStock ? '⚠️ Menipis' : ''}`}
                      </span>
                    </td>
                    <td style={{ color: 'var(--text-muted)' }}>{p.unit || 'pcs'}</td>
                    <td>
                      <span className={`badge ${p.is_active ? 'badge-blue' : 'badge-danger'}`}>
                        {p.is_active ? 'Aktif' : 'Nonaktif'}
                      </span>
                    </td>
                    <td style={{ textAlign: 'right' }}>
                      <div style={{ display: 'inline-flex', gap: '6px' }}>
                        <button
                          className="btn btn-secondary btn-sm"
                          onClick={() => openEditModal(p)}
                          title="Edit Produk"
                        >
                          <Edit size={14} />
                          <span>Edit</span>
                        </button>
                        {p.is_active && (
                          <button
                            className="btn btn-ghost btn-sm"
                            onClick={() => {
                              setProductToDelete(p);
                              setIsDeleteModalOpen(true);
                            }}
                            title="Hapus Produk"
                            style={{ color: 'var(--danger)' }}
                          >
                            <Trash2 size={14} />
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </div>

      {/* Form Modal (Create / Edit) */}
      <Modal
        isOpen={isFormModalOpen}
        onClose={() => setIsFormModalOpen(false)}
        title={editingProduct ? 'Edit Data Produk' : 'Tambah Produk Baru'}
        footer={
          <>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => setIsFormModalOpen(false)}
              disabled={submitting}
            >
              Batal
            </button>
            <button
              type="submit"
              form="product-form"
              className="btn btn-primary"
              disabled={submitting}
            >
              {submitting ? 'Menyimpan...' : editingProduct ? 'Simpan Perubahan' : 'Tambah Produk'}
            </button>
          </>
        }
      >
        <form id="product-form" onSubmit={handleSaveProduct}>
          <div className="form-group">
            <label className="form-label" htmlFor="prod-name">
              Nama Produk <span style={{ color: 'var(--danger)' }}>*</span>
            </label>
            <input
              id="prod-name"
              className="form-control"
              type="text"
              placeholder="Contoh: Minyak Goreng 1L"
              value={formName}
              onChange={(e) => setFormName(e.target.value)}
              required
              autoFocus
            />
          </div>

          <div className="form-group">
            <label className="form-label" htmlFor="prod-cat">
              Kategori
            </label>
            <input
              id="prod-cat"
              className="form-control"
              type="text"
              placeholder="Contoh: Sembako, Minuman, Snack"
              value={formCategory}
              onChange={(e) => setFormCategory(e.target.value)}
              list="cat-suggestions"
            />
            <datalist id="cat-suggestions">
              {categories.map((c) => (
                <option key={c} value={c} />
              ))}
            </datalist>
          </div>

          <div className="form-group">
            <label className="form-label" htmlFor="prod-sell">
              Harga Jual (Rp) <span style={{ color: 'var(--danger)' }}>*</span>
            </label>
            <input
              id="prod-sell"
              className="form-control"
              type="number"
              min="1"
              placeholder="15000"
              value={formSellPrice}
              onChange={(e) => setFormSellPrice(e.target.value ? Number(e.target.value) : '')}
              required
            />
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '14px' }}>
            <div className="form-group">
              <label className="form-label" htmlFor="prod-stock">
                Jumlah Stok <span style={{ color: 'var(--danger)' }}>*</span>
              </label>
              <input
                id="prod-stock"
                className="form-control"
                type="number"
                min="0"
                placeholder="50"
                value={formStock}
                onChange={(e) => setFormStock(e.target.value ? Number(e.target.value) : '')}
                required
              />
            </div>

            <div className="form-group">
              <label className="form-label" htmlFor="prod-unit">
                Satuan Barang
              </label>
              <input
                id="prod-unit"
                className="form-control"
                type="text"
                placeholder="pcs, kg, botol, box"
                value={formUnit}
                onChange={(e) => setFormUnit(e.target.value)}
              />
            </div>
          </div>

          {editingProduct && (
            <div className="form-group" style={{ marginTop: '8px' }}>
              <label style={{ display: 'flex', alignItems: 'center', gap: '8px', cursor: 'pointer' }}>
                <input
                  type="checkbox"
                  checked={formIsActive}
                  onChange={(e) => setFormIsActive(e.target.checked)}
                />
                <span className="form-label" style={{ marginBottom: 0 }}>
                  Status Produk Aktif (Bisa dijual di kasir)
                </span>
              </label>
            </div>
          )}
        </form>
      </Modal>

      {/* Delete Confirmation Modal */}
      <Modal
        isOpen={isDeleteModalOpen}
        onClose={() => setIsDeleteModalOpen(false)}
        title="Konfirmasi Hapus Produk"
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
              onClick={handleDeleteProduct}
              disabled={submitting}
            >
              {submitting ? 'Menonaktifkan...' : 'Ya, Nonaktifkan Produk'}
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
              Apakah Anda yakin ingin menghapus produk "{productToDelete?.name}"?
            </p>
            <p style={{ fontSize: '0.85rem', color: 'var(--text-muted)' }}>
              Produk akan dinonaktifkan (soft-delete) agar riwayat transaksi sebelumnya tetap aman dan
              tidak rusak. Produk ini tidak akan muncul lagi di halaman kasir.
            </p>
          </div>
        </div>
      </Modal>

      {/* Import Menu Modal */}
      <Modal
        isOpen={isImportModalOpen}
        onClose={() => !importing && setIsImportModalOpen(false)}
        title="Impor Menu Produk (CSV)"
        footer={
          <>
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => setIsImportModalOpen(false)}
              disabled={importing}
            >
              Batal
            </button>
            <button
              type="button"
              className="btn btn-primary"
              onClick={() => fileInputRef.current?.click()}
              disabled={importing}
            >
              <Upload size={16} />
              <span>{importing ? 'Mengimpor...' : 'Pilih File CSV'}</span>
            </button>
          </>
        }
      >
        <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
          <div
            style={{
              padding: '12px 14px',
              backgroundColor: 'var(--bg-subtle)',
              borderRadius: 'var(--radius-md)',
              fontSize: '0.82rem',
              color: 'var(--text-muted)',
              lineHeight: 1.5,
            }}
          >
            <div style={{ fontWeight: 600, color: 'var(--text-main)', marginBottom: '4px' }}>
              Format Kolom CSV
            </div>
            <div>
              <code>Nama Produk;Kategori;Harga Jual;Stok;Satuan;Status</code>
            </div>
            <div style={{ marginTop: '6px' }}>
              Pemisah kolom mendukung <code>;</code> maupun <code>,</code>. Kolom{' '}
              <strong>Nama Produk</strong> dan <strong>Harga Jual</strong> wajib diisi.
            </div>
            <button
              type="button"
              className="btn btn-ghost btn-sm"
              onClick={handleDownloadTemplate}
              style={{ marginTop: '8px', paddingLeft: 0 }}
            >
              <Download size={14} />
              <span>Unduh Contoh Template CSV</span>
            </button>
          </div>

          <label
            style={{
              display: 'flex',
              alignItems: 'flex-start',
              justifyContent: 'space-between',
              gap: '14px',
              padding: '12px 14px',
              border: '1px solid var(--border-color)',
              borderRadius: 'var(--radius-md)',
              cursor: 'pointer',
            }}
          >
            <div>
              <div style={{ fontWeight: 600, fontSize: '0.9rem', color: 'var(--text-main)' }}>
                Perbarui produk jika nama sudah ada
              </div>
              <div style={{ fontSize: '0.78rem', color: 'var(--text-muted)', marginTop: '2px' }}>
                {updateExistingOnImport
                  ? 'Aktif: produk dengan nama yang sama akan diperbarui (kategori, harga jual, stok, satuan, status).'
                  : 'Nonaktif: produk yang sudah ada akan dilewati agar data lama tidak tertimpa.'}
              </div>
            </div>
            <input
              type="checkbox"
              checked={updateExistingOnImport}
              onChange={(e) => setUpdateExistingOnImport(e.target.checked)}
              style={{
                width: '18px',
                height: '18px',
                marginTop: '2px',
                accentColor: 'var(--primary)',
                cursor: 'pointer',
                flexShrink: 0,
              }}
            />
          </label>
        </div>
      </Modal>

      {/* Import Result Modal */}
      <Modal
        isOpen={isImportResultModalOpen}
        onClose={() => setIsImportResultModalOpen(false)}
        title="Hasil Impor Menu"
        footer={
          <button className="btn btn-primary" onClick={() => setIsImportResultModalOpen(false)}>
            Tutup
          </button>
        }
      >
        {importResult && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: '1fr 1fr 1fr',
                gap: '10px',
              }}
            >
              <div
                style={{
                  padding: '12px',
                  backgroundColor: 'var(--success-bg)',
                  borderRadius: 'var(--radius-md)',
                  textAlign: 'center',
                }}
              >
                <div style={{ fontSize: '1.35rem', fontWeight: 800, color: 'var(--success)' }}>
                  {importResult.created}
                </div>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>Ditambahkan</div>
              </div>
              <div
                style={{
                  padding: '12px',
                  backgroundColor: 'var(--bg-subtle)',
                  borderRadius: 'var(--radius-md)',
                  textAlign: 'center',
                }}
              >
                <div style={{ fontSize: '1.35rem', fontWeight: 800, color: 'var(--primary)' }}>
                  {importResult.updated}
                </div>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>Diperbarui</div>
              </div>
              <div
                style={{
                  padding: '12px',
                  backgroundColor: 'var(--bg-subtle)',
                  borderRadius: 'var(--radius-md)',
                  textAlign: 'center',
                }}
              >
                <div style={{ fontSize: '1.35rem', fontWeight: 800, color: 'var(--text-main)' }}>
                  {importResult.skipped}
                </div>
                <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>Dilewati</div>
              </div>
            </div>

            {importResult.errors && importResult.errors.length > 0 ? (
              <div>
                <p style={{ fontSize: '0.82rem', fontWeight: 600, marginBottom: '6px' }}>
                  Peringatan ({importResult.errors.length}):
                </p>
                <div
                  style={{
                    maxHeight: '220px',
                    overflowY: 'auto',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: '4px',
                    fontSize: '0.78rem',
                    color: 'var(--warning)',
                    backgroundColor: 'var(--warning-bg)',
                    borderRadius: 'var(--radius-md)',
                    padding: '10px 12px',
                  }}
                >
                  {importResult.errors.map((msg, i) => (
                    <div key={i}>• {msg}</div>
                  ))}
                </div>
              </div>
            ) : (
              <p style={{ fontSize: '0.82rem', color: 'var(--text-muted)' }}>
                Semua baris berhasil diproses tanpa peringatan.
              </p>
            )}
          </div>
        )}
      </Modal>
    </div>
  );
};
