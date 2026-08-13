import { useEffect, useState } from "react";

const EMPTY_FORM = {
  nama: "",
  umur: "",
  nim: "",
  tgl_lahir: "",
  alamat: "",
  id_jurusan: "",
};

function fieldError(errors, field) {
  return errors.find((e) => e.field === field)?.message;
}

export default function MahasiswaForm({
  jurusanList,
  selected,
  serverErrors,
  onSave,
  onUpdate,
  onDelete,
  onReset,
  saving,
}) {
  const [form, setForm] = useState(EMPTY_FORM);
  const [localErrors, setLocalErrors] = useState([]);

  // Saat baris di tabel dipilih, isi form dari data itu. Saat tidak ada
  // yang dipilih (mode tambah baru), form dikosongkan.
  useEffect(() => {
    if (selected) {
      setForm({
        nama: selected.nama,
        umur: String(selected.umur),
        nim: selected.nim,
        tgl_lahir: selected.tgl_lahir,
        alamat: selected.alamat || "",
        id_jurusan: String(selected.id_jurusan),
      });
    } else {
      setForm(EMPTY_FORM);
    }
    setLocalErrors([]);
  }, [selected]);

  const selectedJurusan = jurusanList.find(
    (j) => String(j.id_jurusan) === String(form.id_jurusan)
  );

  const errors = [...localErrors, ...serverErrors];

  function update(field, value) {
    setForm((prev) => ({ ...prev, [field]: value }));
  }

  function validateClientSide() {
    // Validasi ringan di sisi client - untuk UX cepat. Validasi yang
    // benar-benar menentukan tetap ada di backend.
    const errs = [];
    if (!form.nama.trim()) errs.push({ field: "nama", message: "nama wajib diisi" });
    if (!form.umur || Number(form.umur) <= 0 || Number(form.umur) >= 100)
      errs.push({ field: "umur", message: "umur harus antara 1 dan 99" });
    if (!form.nim.trim()) errs.push({ field: "nim", message: "NIM wajib diisi" });
    if (!form.tgl_lahir) errs.push({ field: "tgl_lahir", message: "tanggal lahir wajib diisi" });
    if (!form.id_jurusan) errs.push({ field: "id_jurusan", message: "jurusan wajib dipilih" });
    setLocalErrors(errs);
    return errs.length === 0;
  }

  function toPayload() {
    return {
      nama: form.nama.trim(),
      umur: Number(form.umur),
      nim: form.nim.trim(),
      tgl_lahir: form.tgl_lahir,
      alamat: form.alamat.trim(),
      id_jurusan: Number(form.id_jurusan),
    };
  }

  function handleSave() {
    if (!validateClientSide()) return;
    onSave(toPayload());
  }

  function handleUpdate() {
    if (!validateClientSide()) return;
    onUpdate(selected.id, toPayload());
  }

  function handleReset() {
    setForm(EMPTY_FORM);
    setLocalErrors([]);
    onReset();
  }

  return (
    <div className="card">
      <div className="card-header">
        <h2>{selected ? `Edit Mahasiswa #${selected.id}` : "Tambah Mahasiswa"}</h2>
      </div>

      <div className="form-body">
        <div className={`field ${fieldError(errors, "nama") ? "has-error" : ""}`}>
          <label htmlFor="nama">Nama</label>
          <input
            id="nama"
            value={form.nama}
            onChange={(e) => update("nama", e.target.value)}
            placeholder="Nama lengkap"
          />
          {fieldError(errors, "nama") && (
            <div className="field-error">{fieldError(errors, "nama")}</div>
          )}
        </div>

        <div className={`field ${fieldError(errors, "umur") ? "has-error" : ""}`}>
          <label htmlFor="umur">Umur</label>
          <input
            id="umur"
            type="number"
            min="1"
            max="99"
            value={form.umur}
            onChange={(e) => update("umur", e.target.value)}
          />
          {fieldError(errors, "umur") && (
            <div className="field-error">{fieldError(errors, "umur")}</div>
          )}
        </div>

        <div className={`field ${fieldError(errors, "nim") ? "has-error" : ""}`}>
          <label htmlFor="nim">NIM</label>
          <input
            id="nim"
            value={form.nim}
            onChange={(e) => update("nim", e.target.value)}
            placeholder="Nomor Induk Mahasiswa"
          />
          {fieldError(errors, "nim") && (
            <div className="field-error">{fieldError(errors, "nim")}</div>
          )}
        </div>

        <div className={`field ${fieldError(errors, "tgl_lahir") ? "has-error" : ""}`}>
          <label htmlFor="tgl_lahir">Tgl Lahir</label>
          <input
            id="tgl_lahir"
            type="date"
            value={form.tgl_lahir}
            onChange={(e) => update("tgl_lahir", e.target.value)}
          />
          {fieldError(errors, "tgl_lahir") && (
            <div className="field-error">{fieldError(errors, "tgl_lahir")}</div>
          )}
        </div>

        <div className="field">
          <label htmlFor="alamat">Alamat</label>
          <textarea
            id="alamat"
            value={form.alamat}
            onChange={(e) => update("alamat", e.target.value)}
            placeholder="Alamat domisili"
          />
        </div>

        <div className={`field ${fieldError(errors, "id_jurusan") ? "has-error" : ""}`}>
          <label htmlFor="jurusan">Jurusan</label>
          <select
            id="jurusan"
            value={form.id_jurusan}
            onChange={(e) => update("id_jurusan", e.target.value)}
          >
            <option value="">Pilih jurusan...</option>
            {jurusanList.map((j) => (
              <option key={j.id_jurusan} value={j.id_jurusan}>
                {j.nama_jurusan} ({j.jenjang})
              </option>
            ))}
          </select>
          {fieldError(errors, "id_jurusan") && (
            <div className="field-error">{fieldError(errors, "id_jurusan")}</div>
          )}
        </div>

        {/* Fakultas & Jenjang bukan input bebas - keduanya ikut nempel
            dari jurusan yang dipilih di atas, karena memang berelasi
            lewat id_jurusan, bukan field independen. */}
        <div className="jurusan-meta">
          <div className="field readonly">
            <label>Fakultas</label>
            <input value={selectedJurusan?.fakultas || ""} readOnly tabIndex={-1} />
          </div>
          <div className="field readonly">
            <label>Jenjang</label>
            <input value={selectedJurusan?.jenjang || ""} readOnly tabIndex={-1} />
          </div>
        </div>

        <div className="form-actions">
          <button type="button" className="btn btn-secondary" onClick={handleReset}>
            Reset
          </button>
          <button
            type="button"
            className="btn btn-secondary"
            disabled={!selected || saving}
            onClick={handleUpdate}
          >
            Update
          </button>
          <button type="button" className="btn btn-primary" disabled={saving} onClick={handleSave}>
            {selected ? "Save as Baru" : "Save"}
          </button>
          <button
            type="button"
            className="btn btn-danger"
            disabled={!selected || saving}
            onClick={() => onDelete(selected.id)}
          >
            Delete
          </button>
        </div>
      </div>
    </div>
  );
}
