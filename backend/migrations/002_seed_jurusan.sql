INSERT INTO jurusan (nama_jurusan, fakultas, jenjang) VALUES
    ('Teknik Informatika', 'Fakultas Teknik', 'S1'),
    ('Sistem Informasi', 'Fakultas Teknik', 'S1'),
    ('Teknik Elektro', 'Fakultas Teknik', 'S1'),
    ('Manajemen', 'Fakultas Ekonomi dan Bisnis', 'S1'),
    ('Akuntansi', 'Fakultas Ekonomi dan Bisnis', 'S1'),
    ('Ilmu Komunikasi', 'Fakultas Ilmu Sosial dan Ilmu Politik', 'S1'),
    ('Teknik Informatika', 'Fakultas Teknik', 'D3'),
    ('Magister Teknik Informatika', 'Fakultas Teknik', 'S2')
ON CONFLICT DO NOTHING;
