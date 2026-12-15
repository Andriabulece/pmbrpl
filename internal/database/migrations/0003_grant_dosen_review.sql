-- Bug A: dosen memerlukan izin review pendaftaran dan verifikasi berkas.
-- Tanpa izin ini, tombol "Ubah Status" dan "Verifikasi" pada halaman dosen
-- selalu ditolak backend dengan "403 akses ditolak".
--
-- Migrasi dibuat terpisah (bukan mengubah 0002) agar database yang sudah
-- pernah dimigrasi tetap menerima penambahan izin ini.
INSERT INTO `hak_akses_permission` (`hak_akses_id`, `permission_id`)
SELECT h.id, p.id
FROM `hak_akses` h
JOIN `permission` p ON p.code IN ('pendaftaran:review', 'berkas:verify')
WHERE h.code = 'dosen'
  AND NOT EXISTS (
      SELECT 1 FROM `hak_akses_permission` hp
      WHERE hp.hak_akses_id = h.id AND hp.permission_id = p.id
  );
