package models

// Jurusan merepresentasikan tabel jurusan. Dipakai sebagai sumber
// dropdown di frontend - Fakultas & Jenjang bukan input bebas, tapi
// ikut nempel dari jurusan yang dipilih.
type Jurusan struct {
	IDJurusan   int    `json:"id_jurusan"`
	NamaJurusan string `json:"nama_jurusan"`
	Fakultas    string `json:"fakultas"`
	Jenjang     string `json:"jenjang"`
}

// Mahasiswa dipakai sebagai request body untuk create/update.
type Mahasiswa struct {
	ID        int    `json:"id"`
	Nama      string `json:"nama"`
	Umur      int    `json:"umur"`
	NIM       string `json:"nim"`
	TglLahir  string `json:"tgl_lahir"` // format: YYYY-MM-DD
	Alamat    string `json:"alamat"`
	IDJurusan int    `json:"id_jurusan"`
}

// MahasiswaDetail dipakai untuk response list & get detail, sudah
// di-join dengan data jurusan supaya frontend tidak perlu request
// terpisah untuk tiap baris.
type MahasiswaDetail struct {
	Mahasiswa
	NamaJurusan string `json:"nama_jurusan"`
	Fakultas    string `json:"fakultas"`
	Jenjang     string `json:"jenjang"`
}

// ValidationError merepresentasikan satu field yang gagal validasi.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ErrorResponse adalah bentuk baku semua response error di API ini.
type ErrorResponse struct {
	Errors []ValidationError `json:"errors"`
}
