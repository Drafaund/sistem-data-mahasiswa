import { useEffect, useState, useCallback } from "react";
import "./App.css";
import MahasiswaForm from "./components/MahasiswaForm";
import MahasiswaTable from "./components/MahasiswaTable";
import {
  listMahasiswa,
  createMahasiswa,
  updateMahasiswa,
  deleteMahasiswa,
  listJurusan,
  exportUrl,
} from "./api/client";

export default function App() {
  const [data, setData] = useState([]);
  const [jurusanList, setJurusanList] = useState([]);
  const [search, setSearch] = useState("");
  const [selected, setSelected] = useState(null);
  const [serverErrors, setServerErrors] = useState([]);
  const [saving, setSaving] = useState(false);
  const [banner, setBanner] = useState(null); // { type: 'error' | 'success', message }

  const refresh = useCallback(async (searchTerm = search) => {
    try {
      const rows = await listMahasiswa(searchTerm);
      setData(rows || []);
    } catch (err) {
      setBanner({ type: "error", message: err.message });
    }
  }, [search]);

  // Load awal: jurusan (buat dropdown) + list mahasiswa.
  useEffect(() => {
    listJurusan()
      .then(setJurusanList)
      .catch((err) => setBanner({ type: "error", message: err.message }));
    refresh("");
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Debounce search supaya tidak nembak API tiap ketikan.
  useEffect(() => {
    const timer = setTimeout(() => refresh(search), 300);
    return () => clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [search]);

  function clearBannerLater() {
    setTimeout(() => setBanner(null), 3000);
  }

  async function handleSave(payload) {
    setSaving(true);
    setServerErrors([]);
    try {
      await createMahasiswa(payload);
      setBanner({ type: "success", message: "Data mahasiswa berhasil disimpan." });
      setSelected(null);
      await refresh();
    } catch (err) {
      setServerErrors(err.fieldErrors?.length ? err.fieldErrors : [{ message: err.message }]);
      setBanner({ type: "error", message: err.message });
    } finally {
      setSaving(false);
      clearBannerLater();
    }
  }

  async function handleUpdate(id, payload) {
    setSaving(true);
    setServerErrors([]);
    try {
      await updateMahasiswa(id, payload);
      setBanner({ type: "success", message: "Data mahasiswa berhasil diperbarui." });
      await refresh();
    } catch (err) {
      setServerErrors(err.fieldErrors?.length ? err.fieldErrors : [{ message: err.message }]);
      setBanner({ type: "error", message: err.message });
    } finally {
      setSaving(false);
      clearBannerLater();
    }
  }

  async function handleDelete(id) {
    if (!window.confirm("Hapus data mahasiswa ini?")) return;
    setSaving(true);
    try {
      await deleteMahasiswa(id);
      setBanner({ type: "success", message: "Data mahasiswa berhasil dihapus." });
      setSelected(null);
      await refresh();
    } catch (err) {
      setBanner({ type: "error", message: err.message });
    } finally {
      setSaving(false);
      clearBannerLater();
    }
  }

  function handleReset() {
    setSelected(null);
    setServerErrors([]);
  }

  function handleExport(format) {
    window.open(exportUrl(format, search), "_blank");
  }

  return (
    <div className="page">
      <header className="page-header">
        <span className="eyebrow">Aplikasi 1 · React + Go + PostgreSQL</span>
        <h1>SIM Mahasiswa</h1>
        <p>Kelola data mahasiswa dan jurusan lewat REST API.</p>
      </header>

      {banner && (
        <div className={`banner banner-${banner.type}`} style={{ marginBottom: 16 }}>
          {banner.message}
        </div>
      )}

      <div className="layout">
        <MahasiswaForm
          jurusanList={jurusanList}
          selected={selected}
          serverErrors={serverErrors}
          saving={saving}
          onSave={handleSave}
          onUpdate={handleUpdate}
          onDelete={handleDelete}
          onReset={handleReset}
        />

        <MahasiswaTable
          data={data}
          search={search}
          onSearchChange={setSearch}
          selectedId={selected?.id}
          onSelectRow={setSelected}
          onExport={handleExport}
        />
      </div>
    </div>
  );
}
