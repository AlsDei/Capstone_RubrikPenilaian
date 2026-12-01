-- Revisi ERD: total nilai per penilai pada tabel penugasan.
-- NULL sampai penilai mengirim penilaiannya.
ALTER TABLE penugasan
    ADD COLUMN IF NOT EXISTS nilai_total NUMERIC(5,2)
    CONSTRAINT penugasan_nilai_total_rentang
    CHECK (nilai_total IS NULL OR (nilai_total >= 0 AND nilai_total <= 100));

-- Isi data lama dari penilaian yang sudah dikirim (aman dijalankan ulang).
UPDATE penugasan p
SET nilai_total = t.total
FROM (
    SELECT pn.penugasan_id, round(sum(s.nilai * k.bobot) / 100.0, 2) AS total
    FROM penilaian pn
    JOIN skor s     ON s.penilaian_id = pn.id
    JOIN kriteria k ON k.id = s.kriteria_id
    WHERE pn.status = 'dikirim'
    GROUP BY pn.penugasan_id
) t
WHERE t.penugasan_id = p.id;