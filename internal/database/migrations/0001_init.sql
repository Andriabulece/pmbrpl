-- Skema inti PMB RPL: RBAC + pendaftaran mahasiswa baru.
-- Semua tabel memakai InnoDB agar foreign key dan transaksi berjalan.

CREATE TABLE `user` (
    `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `username`      VARCHAR(50)  NOT NULL,
    `email`         VARCHAR(100) NOT NULL,
    `password_hash` VARCHAR(255) NOT NULL,
    `nama_lengkap`  VARCHAR(150) NOT NULL DEFAULT '',
    `is_active`     TINYINT(1)   NOT NULL DEFAULT 1,
    `created_at`    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`    DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uq_user_username` (`username`),
    UNIQUE KEY `uq_user_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `hak_akses` (
    `id`        BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `code`      VARCHAR(40) NOT NULL,
    `name`      VARCHAR(80) NOT NULL,
    `level`     TINYINT     NOT NULL DEFAULT 99,
    `is_scoped` TINYINT(1)  NOT NULL DEFAULT 0,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uq_hak_akses_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `permission` (
    `id`   BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `code` VARCHAR(60) NOT NULL,
    `name` VARCHAR(100) NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uq_permission_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `hak_akses_permission` (
    `hak_akses_id`  BIGINT UNSIGNED NOT NULL,
    `permission_id` BIGINT UNSIGNED NOT NULL,
    PRIMARY KEY (`hak_akses_id`, `permission_id`),
    CONSTRAINT `fk_hap_hak_akses` FOREIGN KEY (`hak_akses_id`) REFERENCES `hak_akses` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_hap_permission` FOREIGN KEY (`permission_id`) REFERENCES `permission` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `program_studi` (
    `id`   BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `code` VARCHAR(10) NOT NULL,
    `name` VARCHAR(80) NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uq_program_studi_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Cakupan prodi hanya dipakai role ter-scope (ka_prodi, staft_prodi, dosen).
CREATE TABLE `user_hak_akses` (
    `user_id`     BIGINT UNSIGNED NOT NULL,
    `hak_akses_id` BIGINT UNSIGNED NOT NULL,
    `prodi_id`    BIGINT UNSIGNED NULL,
    `assigned_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`user_id`, `hak_akses_id`),
    KEY `idx_uhp_prodi` (`prodi_id`),
    CONSTRAINT `fk_uhp_user` FOREIGN KEY (`user_id`) REFERENCES `user` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_uhp_hak_akses` FOREIGN KEY (`hak_akses_id`) REFERENCES `hak_akses` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_uhp_prodi` FOREIGN KEY (`prodi_id`) REFERENCES `program_studi` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `pendaftaran` (
    `id`                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `user_id`             BIGINT UNSIGNED NOT NULL,
    `prodi_id`            BIGINT UNSIGNED NOT NULL,
    `nama_lengkap`        VARCHAR(150) NOT NULL,
    `nama_ibu_kandung`    VARCHAR(150) NOT NULL,
    `tempat_lahir`        VARCHAR(100) NOT NULL,
    `tanggal_lahir`       DATE         NOT NULL,
    `jenis_kelamin`       ENUM('L', 'P') NOT NULL,
    `agama`               VARCHAR(30)  NOT NULL,
    `nik_noktp`           CHAR(16)     NOT NULL,
    `alamat`              VARCHAR(255) NOT NULL,
    `rt`                  VARCHAR(5)   NOT NULL,
    `rw`                  VARCHAR(5)   NOT NULL,
    `desa_kelurahan`      VARCHAR(100) NOT NULL,
    `kecamatan`           VARCHAR(100) NOT NULL,
    `kabupaten_kota`      VARCHAR(100) NOT NULL,
    `provinsi`            VARCHAR(100) NOT NULL,
    `no_wa`               VARCHAR(20)  NOT NULL,
    `no_npwp`             VARCHAR(20)  NOT NULL DEFAULT '',
    `alamat_email`        VARCHAR(100) NOT NULL,
    `pendidikan_terakhir` VARCHAR(30)  NOT NULL,
    `tahun_lulus_sma`     SMALLINT     NOT NULL,
    `status`              ENUM('draft', 'diajukan', 'diverifikasi', 'diterima', 'ditolak')
                          NOT NULL DEFAULT 'draft',
    `catatan_status`      TEXT NOT NULL DEFAULT '',
    `created_at`          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`          DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uq_pendaftaran_user` (`user_id`),
    UNIQUE KEY `uq_pendaftaran_nik` (`nik_noktp`),
    KEY `idx_pendaftaran_prodi_status` (`prodi_id`, `status`),
    CONSTRAINT `fk_pendaftaran_user` FOREIGN KEY (`user_id`) REFERENCES `user` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_pendaftaran_prodi` FOREIGN KEY (`prodi_id`) REFERENCES `program_studi` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Field asesmen belum dirinci pada issue, kolom di bawah adalah placeholder
-- umum (nama asesmen, nilai, catatan) dan mudah ditambah kemudian.
CREATE TABLE `assesmen` (
    `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `pendaftaran_id` BIGINT UNSIGNED NOT NULL,
    `nama_assesmen` VARCHAR(100) NOT NULL,
    `nilai`         DECIMAL(6,2) NOT NULL DEFAULT 0,
    `catatan`       TEXT NOT NULL DEFAULT '',
    `dinilai_oleh`  BIGINT UNSIGNED NOT NULL,
    `created_at`    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_assesmen_pendaftaran` (`pendaftaran_id`),
    CONSTRAINT `fk_assesmen_pendaftaran` FOREIGN KEY (`pendaftaran_id`) REFERENCES `pendaftaran` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_assesmen_penilai` FOREIGN KEY (`dinilai_oleh`) REFERENCES `user` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `pengalaman_kerja` (
    `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `pendaftaran_id`   BIGINT UNSIGNED NOT NULL,
    `nama_perusahaan`  VARCHAR(150) NOT NULL,
    `posisi`           VARCHAR(100) NOT NULL DEFAULT '',
    `tahun_mulai`      SMALLINT NOT NULL,
    `tahun_selesai`    SMALLINT NOT NULL DEFAULT 0,
    `keterangan`       TEXT NULL,
    `created_at`       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY `idx_pengalaman_pendaftaran` (`pendaftaran_id`),
    CONSTRAINT `fk_pengalaman_pendaftaran` FOREIGN KEY (`pendaftaran_id`) REFERENCES `pendaftaran` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `berkas` (
    `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `pendaftaran_id` BIGINT UNSIGNED NOT NULL,
    `jenis`          ENUM(
                        'ijazah_sma', 'tn_sma',
                        'ijazah_d3s1s2', 'tn_d3s1s2',
                        'ijazah_akmil', 'tn_ijazah_akmil',
                        'ktp', 'kk', 'sk', 'akte_lahir', 'npwp',
                        'pendukung', 'bukti_bayar'
                     ) NOT NULL,
    `nama_asli`      VARCHAR(255) NOT NULL,
    `path`           VARCHAR(255) NOT NULL,
    `mime_type`      VARCHAR(100) NOT NULL DEFAULT '',
    `ukuran`         BIGINT UNSIGNED NOT NULL DEFAULT 0,
    `status`         ENUM('menunggu', 'valid', 'ditolak') NOT NULL DEFAULT 'menunggu',
    `catatan`        TEXT NOT NULL DEFAULT '',
    `uploaded_at`    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `verified_by`    BIGINT UNSIGNED NULL,
    `verified_at`    DATETIME NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uq_berkas_pendaftaran_jenis` (`pendaftaran_id`, `jenis`),
    CONSTRAINT `fk_berkas_pendaftaran` FOREIGN KEY (`pendaftaran_id`) REFERENCES `pendaftaran` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_berkas_verifier` FOREIGN KEY (`verified_by`) REFERENCES `user` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
