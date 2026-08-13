// Semua komunikasi ke backend lewat file ini. Komponen React TIDAK PERNAH
// query database atau tahu soal Postgres - cuma manggil fungsi di sini,
// yang di baliknya cuma manggil REST API.

const BASE_URL = import.meta.env.VITE_API_URL || "http://localhost:8080/api";

async function request(path, options = {}) {
  const res = await fetch(`${BASE_URL}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });

  if (res.status === 204) return null;

  const body = await res.json().catch(() => null);

  if (!res.ok) {
    const message = body?.errors?.[0]?.message || "Terjadi kesalahan pada server";
    const error = new Error(message);
    error.fieldErrors = body?.errors || [];
    error.status = res.status;
    throw error;
  }

  return body;
}

export function listMahasiswa(search = "") {
  const query = search ? `?search=${encodeURIComponent(search)}` : "";
  return request(`/mahasiswa${query}`);
}

export function createMahasiswa(data) {
  return request("/mahasiswa", { method: "POST", body: JSON.stringify(data) });
}

export function updateMahasiswa(id, data) {
  return request(`/mahasiswa/${id}`, { method: "PUT", body: JSON.stringify(data) });
}

export function deleteMahasiswa(id) {
  return request(`/mahasiswa/${id}`, { method: "DELETE" });
}

export function listJurusan() {
  return request("/jurusan");
}

export function exportUrl(format, search = "") {
  const query = new URLSearchParams({ format, ...(search ? { search } : {}) });
  return `${BASE_URL}/mahasiswa/export?${query.toString()}`;
}
