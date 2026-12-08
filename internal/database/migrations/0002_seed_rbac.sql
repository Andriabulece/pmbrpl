-- Data awal RBAC: daftar hak akses, permission, dan pemetaannya.
-- Password superadmin TIDAK disimpan di sini; dibuat saat seed aplikasi
-- memakai variabel lingkungan SUPERADMIN_USERNAME / SUPERADMIN_PASSWORD.

INSERT INTO `program_studi` (`code`, `name`) VALUES
    ('IP',   'Informatika'),
    ('HI',   'Sistem Informasi'),
    ('MIP',  'Magister Informatika'),
    ('MHI',  'Magister Sistem Informasi'),
    ('S3IP', 'Doktor Informatika');

INSERT INTO `hak_akses` (`code`, `name`, `level`, `is_scoped`) VALUES
    ('superadmin',  'Super Admin',            0, 0),
    ('admin',       'Admin',                  1, 0),
    ('dekan',       'Dekan',                  2, 0),
    ('wakil_dekan', 'Wakil Dekan',            2, 0),
    ('ka_bagtu',    'Kepala Bagian Tata Usaha', 2, 0),
    ('keuangan',    'Keuangan',               2, 0),
    ('ka_prodi',    'Ketua Program Studi',    3, 1),
    ('staft_prodi', 'Staf Program Studi',     3, 1),
    ('dosen',       'Dosen',                  3, 1),
    ('mahasiswa',   'Mahasiswa',              4, 0);

INSERT INTO `permission` (`code`, `name`) VALUES
    ('*',                    'Semua akses'),
    ('user:manage',          'Kelola pengguna'),
    ('role:manage',          'Kelola hak akses'),
    ('pendaftaran:create',   'Buat pendaftaran'),
    ('pendaftaran:read',     'Lihat pendaftaran'),
    ('pendaftaran:read_all', 'Lihat semua pendaftaran'),
    ('pendaftaran:update',   'Ubah pendaftaran sendiri'),
    ('pendaftaran:review',   'Verifikasi/ubah status pendaftaran'),
    ('berkas:upload',        'Unggah berkas'),
    ('berkas:read',          'Lihat berkas'),
    ('berkas:read_all',      'Lihat semua berkas'),
    ('berkas:verify',        'Verifikasi berkas'),
    ('berkas:verify_payment','Verifikasi bukti pembayaran'),
    ('assesmen:create',      'Input asesmen'),
    ('assesmen:read',        'Lihat asesmen'),
    ('pengalaman:manage',    'Kelola pengalaman kerja sendiri'),
    ('pengalaman:read',      'Lihat pengalaman kerja');

-- Superadmin: seluruh permission (termasuk wildcard).
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p WHERE h.code = 'superadmin';

-- Admin
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p
ON p.code IN ('user:manage', 'role:manage', 'pendaftaran:read_all',
              'pendaftaran:review', 'berkas:read_all', 'berkas:verify',
              'assesmen:read', 'pengalaman:read')
WHERE h.code = 'admin';

-- Dekan dan Wakil Dekan: baca seluruh data akademik.
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p
ON p.code IN ('pendaftaran:read_all', 'berkas:read_all', 'assesmen:read', 'pengalaman:read')
WHERE h.code IN ('dekan', 'wakil_dekan');

-- Kabag TU: verifikasi pendaftaran dan berkas.
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p
ON p.code IN ('pendaftaran:read_all', 'pendaftaran:review', 'berkas:read_all',
              'berkas:verify', 'assesmen:read', 'pengalaman:read')
WHERE h.code = 'ka_bagtu';

-- Keuangan: hanya verifikasi bukti pembayaran.
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p
ON p.code IN ('pendaftaran:read_all', 'berkas:read_all', 'berkas:verify_payment')
WHERE h.code = 'keuangan';

-- Ketua Prodi (ter-scope prodi): baca + review pendaftaran, input asesmen.
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p
ON p.code IN ('pendaftaran:read', 'pendaftaran:review', 'berkas:read',
              'berkas:verify', 'assesmen:create', 'assesmen:read', 'pengalaman:read')
WHERE h.code = 'ka_prodi';

-- Staf Prodi (ter-scope prodi).
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p
ON p.code IN ('pendaftaran:read', 'berkas:read', 'berkas:verify',
              'assesmen:read', 'pengalaman:read')
WHERE h.code = 'staft_prodi';

-- Dosen (ter-scope prodi).
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p
ON p.code IN ('pendaftaran:read', 'berkas:read', 'assesmen:create',
              'assesmen:read', 'pengalaman:read')
WHERE h.code = 'dosen';

-- Mahasiswa: hanya data miliknya sendiri.
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id FROM `hak_akses` h JOIN `permission` p
ON p.code IN ('pendaftaran:create', 'pendaftaran:read', 'pendaftaran:update',
              'berkas:upload', 'berkas:read', 'assesmen:read', 'pengalaman:manage')
WHERE h.code = 'mahasiswa';
