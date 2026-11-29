import { useEffect, useState } from 'react';
import { api, extractList } from '../services/api';

const EMPTY_FORM = {
  name: '',
  location: '',
  day_number: 1,
  notes: '',
};

const PAGE_LIMIT = 5;

export default function SpotSection({
  itineraryId,
  selectedSpotId,
  onSelectSpot,
  onNotify,
  refreshKey,
}) {
  const [spots, setSpots] = useState([]);
  const [form, setForm] = useState(EMPTY_FORM);
  const [editingId, setEditingId] = useState(null);
  const [loading, setLoading] = useState(false);

  // State pencarian, filter, dan pagination
  const [search, setSearch] = useState('');
  const [dayFilter, setDayFilter] = useState('');
  const [page, setPage] = useState(1);
  const [meta, setMeta] = useState({
    page: 1,
    limit: PAGE_LIMIT,
    total_data: 0,
    total_pages: 1,
  });

  async function fetchSpots() {
    setLoading(true);

    try {
      const res = await api.listSpots({
        itinerary_id: itineraryId,
        search: search.trim(),
        day_number: dayFilter,
        page,
        limit: PAGE_LIMIT,
      });

      const data = extractList(res);
      setSpots(data);

      setMeta(res?.meta || {
        page,
        limit: PAGE_LIMIT,
        total_data: data.length,
        total_pages: 1,
      });

      if (
        data.length > 0 &&
        !data.some((s) => String(s.id) === String(selectedSpotId))
      ) {
        onSelectSpot(data[0].id);
      } else if (data.length === 0) {
        onSelectSpot('');
      }
    } catch (err) {
      onNotify('error', `Spots: ${err.message}`);
      setSpots([]);
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    fetchSpots();
  }, [itineraryId, refreshKey, search, dayFilter, page]);

  function startEdit(spot) {
    setEditingId(spot.id);
    setForm({
      name: spot.name || '',
      location: spot.location || '',
      day_number: spot.day_number || 1,
      notes: spot.notes || '',
    });
  }

  function cancelEdit() {
    setEditingId(null);
    setForm(EMPTY_FORM);
  }

  async function handleSubmit(e) {
    e.preventDefault();

    if (!itineraryId) {
      onNotify('error', 'Pilih atau buat Itinerary terlebih dahulu.');
      return;
    }

    setLoading(true);

    try {
      const payload = {
        itinerary_id: Number(itineraryId),
        name: form.name.trim(),
        location: form.location.trim(),
        day_number: Number(form.day_number) || 1,
        notes: form.notes.trim(),
      };

      if (editingId) {
        await api.updateSpot(editingId, payload);
        onNotify('success', 'Spot berhasil diperbarui.');
      } else {
        const res = await api.createSpot(payload);
        const createdId = res?.data?.id || res?.id;

        if (createdId) {
          onSelectSpot(createdId);
        }

        onNotify('success', 'Spot baru berhasil ditambahkan.');
      }

      cancelEdit();
      setPage(1);
      await fetchSpots();
    } catch (err) {
      onNotify('error', err.message);
    } finally {
      setLoading(false);
    }
  }

  async function handleDelete(id) {
    const confirmed = window.confirm(
      'Apakah kamu yakin ingin menghapus Spot ini?'
    );

    if (!confirmed) return;

    setLoading(true);

    try {
      await api.deleteSpot(id);

      if (String(selectedSpotId) === String(id)) {
        onSelectSpot('');
      }

      onNotify('success', 'Spot berhasil dihapus.');
      await fetchSpots();
    } catch (err) {
      onNotify('error', err.message);
    } finally {
      setLoading(false);
    }
  }

  const totalPages = Math.max(1, Number(meta.total_pages) || 1);

  function handleSearchChange(value) {
    setSearch(value);
    setPage(1);
  }

  function handleDayChange(value) {
    setDayFilter(value);
    setPage(1);
  }

  return (
    <section className="card">
      <div className="card-header">
        <div>
          <h2>3. Spots (Destinasi)</h2>
          <p className="muted">
            Itinerary aktif:{' '}
            <strong>
              {itineraryId ? `#${itineraryId}` : 'Belum dipilih'}
            </strong>
          </p>
        </div>

        <button
          type="button"
          className="btn btn-ghost btn-sm"
          onClick={fetchSpots}
          disabled={loading}
        >
          Refresh
        </button>
      </div>

      {/* Form tambah dan edit Spot */}
      <form onSubmit={handleSubmit} className="form-grid">
        <label>
          Nama Destinasi *
          <input
            type="text"
            placeholder="Contoh: Pantai Kuta"
            value={form.name}
            onChange={(e) =>
              setForm({ ...form, name: e.target.value })
            }
            required
          />
        </label>

        <label>
          Lokasi
          <input
            type="text"
            placeholder="Contoh: Badung, Bali"
            value={form.location}
            onChange={(e) =>
              setForm({ ...form, location: e.target.value })
            }
          />
        </label>

        <label>
          Hari Ke-
          <input
            type="number"
            min="1"
            value={form.day_number}
            onChange={(e) =>
              setForm({ ...form, day_number: e.target.value })
            }
          />
        </label>

        <label>
          Catatan Singkat
          <input
            type="text"
            placeholder="Opsional"
            value={form.notes}
            onChange={(e) =>
              setForm({ ...form, notes: e.target.value })
            }
          />
        </label>

        <div className="form-actions span-2">
          <button
            type="submit"
            className="btn btn-primary"
            disabled={loading || !itineraryId}
          >
            {editingId ? 'Simpan Spot' : 'Tambah Spot'}
          </button>

          {editingId && (
            <button
              type="button"
              className="btn btn-ghost"
              onClick={cancelEdit}
            >
              Batal
            </button>
          )}
        </div>
      </form>

      {/* Pencarian dan filter */}
      <div className="filter-section">
        <h3>Cari dan Filter Spot</h3>

        <div className="form-grid">
          <label>
            Cari Destinasi
            <input
              type="text"
              placeholder="Cari nama atau lokasi..."
              value={search}
              onChange={(e) => handleSearchChange(e.target.value)}
            />
          </label>

          <label>
            Filter Hari Kunjungan
            <select
              value={dayFilter}
              onChange={(e) => handleDayChange(e.target.value)}
            >
              <option value="">Semua Hari</option>
              <option value="1">Hari ke-1</option>
              <option value="2">Hari ke-2</option>
              <option value="3">Hari ke-3</option>
              <option value="4">Hari ke-4</option>
              <option value="5">Hari ke-5</option>
            </select>
          </label>
        </div>
      </div>

      {/* Daftar Spot */}
      <div className="item-list">
        {loading ? (
          <p className="empty-state">Memuat data Spot...</p>
        ) : spots.length === 0 ? (
          <p className="empty-state">
            Tidak ada Spot yang ditemukan.
          </p>
        ) : (
          spots.map((spot) => {
            const isSelected =
              String(spot.id) === String(selectedSpotId);

            return (
              <div
                key={spot.id}
                className={
                  isSelected
                    ? 'item-row item-selected'
                    : 'item-row'
                }
              >
                <div
                  onClick={() => onSelectSpot(spot.id)}
                  className="clickable"
                >
                  <strong>
                    #{spot.id} — {spot.name}
                  </strong>

                  <div className="muted">
                    {spot.location || 'Lokasi belum diisi'}
                    {spot.day_number
                      ? ` • Hari ke-${spot.day_number}`
                      : ''}
                  </div>

                  {spot.notes && (
                    <div className="muted">
                      {spot.notes}
                    </div>
                  )}
                </div>

                <div className="row-actions">
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() => onSelectSpot(spot.id)}
                  >
                    {isSelected ? 'Dipilih' : 'Catatan'}
                  </button>

                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    onClick={() => startEdit(spot)}
                    disabled={loading}
                  >
                    Edit
                  </button>

                  <button
                    type="button"
                    className="btn btn-danger btn-sm"
                    onClick={() => handleDelete(spot.id)}
                    disabled={loading}
                  >
                    Hapus
                  </button>
                </div>
              </div>
            );
          })
        )}
      </div>

      {/* Informasi dan navigasi pagination */}
      <div className="pagination">
        <p className="muted">
          Total data: <strong>{meta.total_data || 0}</strong>
          {' • '}
          Halaman {page} dari {totalPages}
        </p>

        <div className="row-actions">
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            disabled={page <= 1 || loading}
            onClick={() => setPage((current) => current - 1)}
          >
            Sebelumnya
          </button>

          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={page >= totalPages || loading}
            onClick={() => setPage((current) => current + 1)}
          >
            Berikutnya
          </button>
        </div>
      </div>
    </section>
  );
}
