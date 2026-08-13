const EXPORT_FORMATS = [
  { key: "excel", label: "Excel" },
  { key: "pdf", label: "PDF" },
  { key: "csv", label: "CSV" },
  { key: "json", label: "JSON" },
];

export default function MahasiswaTable({ data, search, onSearchChange, selectedId, onSelectRow, onExport }) {
  return (
    <div className="card">
      <div className="card-header">
        <h2>List Data Mahasiswa</h2>
      </div>

      <div className="list-toolbar">
        <div className="search-box">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <circle cx="11" cy="11" r="7" />
            <line x1="21" y1="21" x2="16.65" y2="16.65" />
          </svg>
          <input
            value={search}
            onChange={(e) => onSearchChange(e.target.value)}
            placeholder="Cari nama atau NIM..."
          />
        </div>

        <div className="export-menu">
          {EXPORT_FORMATS.map((f) => (
            <button
              key={f.key}
              type="button"
              className="btn btn-ghost"
              onClick={() => onExport(f.key)}
              title={`Export ke ${f.label}`}
            >
              {f.label}
            </button>
          ))}
        </div>
      </div>

      <div className="table-wrap">
        {data.length === 0 ? (
          <div className="empty-state">Belum ada data mahasiswa yang cocok.</div>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Nama</th>
                <th>NIM</th>
                <th>Umur</th>
                <th>Jurusan</th>
                <th>Fakultas</th>
                <th>Jenjang</th>
              </tr>
            </thead>
            <tbody>
              {data.map((m) => (
                <tr
                  key={m.id}
                  className={String(m.id) === String(selectedId) ? "selected" : ""}
                  onClick={() => onSelectRow(m)}
                >
                  <td>{m.nama}</td>
                  <td>
                    <span className="nim-badge">{m.nim}</span>
                  </td>
                  <td>{m.umur}</td>
                  <td>{m.nama_jurusan}</td>
                  <td>{m.fakultas}</td>
                  <td>{m.jenjang}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
