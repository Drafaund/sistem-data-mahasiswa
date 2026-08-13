CREATE TABLE IF NOT EXISTS jurusan (
    id_jurusan   SERIAL PRIMARY KEY,
    nama_jurusan VARCHAR(100) NOT NULL,
    fakultas     VARCHAR(100) NOT NULL,
    jenjang      VARCHAR(10)  NOT NULL
);

CREATE TABLE IF NOT EXISTS mahasiswa (
    id          SERIAL PRIMARY KEY,
    nama        VARCHAR(100) NOT NULL,
    umur        INT NOT NULL CHECK (umur > 0 AND umur < 100),
    nim         VARCHAR(20) UNIQUE NOT NULL,
    tgl_lahir   DATE NOT NULL,
    alamat      TEXT,
    id_jurusan  INT NOT NULL REFERENCES jurusan(id_jurusan)
);
