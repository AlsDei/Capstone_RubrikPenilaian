package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/AlsDei/Capstone_RubrikPenilaian/internal/domain"
	"github.com/jackc/pgx/v5/pgconn"
)

// kunciHasil mengambil row-level lock FOR UPDATE pada hasil_komponen.
func kunciHasil(ctx context.Context, tx *sql.Tx, kodeKelompok, komponen string) (string, error) {
	if _, err := tx.ExecContext(ctx, `SET LOCAL lock_timeout = '5s'`); err != nil {
		return "", err
	}
	var status string
	err := tx.QueryRowContext(ctx, `
		SELECT status FROM hasil_komponen
		WHERE kode_kelompok = $1 AND komponen = $2
		FOR UPDATE`, kodeKelompok, komponen).Scan(&status)
	if err != nil {
		var pgErr *pgconn.PgError
		// lock_not_available / timeout
		if errors.As(err, &pgErr) && pgErr.Code == "55P03" {
			return "", ErrSedangDiproses
		}
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrTidakDitemukan
		}
		return "", err
	}
	return status, nil
}

func (r *penilaianRepo) SimpanDrafTx(ctx context.Context, penugasanID int64, aktor, catatan string, skor []SkorItem) (*PenilaianDetail, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var penilai, kodeKelompok, komponen string
	var rubrikID int64
	err = tx.QueryRowContext(ctx, `
		SELECT p.penilai, p.kode_kelompok, p.komponen, km.rubrik_id
		FROM penugasan p
		JOIN komponen km ON km.kode = p.komponen
		WHERE p.id = $1`, penugasanID).Scan(&penilai, &kodeKelompok, &komponen, &rubrikID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	if err != nil {
		return nil, err
	}
	if penilai != aktor {
		return nil, ErrBukanMilik
	}

	// Kunci baris hasil_komponen sebelum menulis apa pun
	statusKomp, err := kunciHasil(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	if statusKomp != "berjalan" {
		return nil, ErrNilaiTerkunci
	}

	if err := validasiKriteriaMilikRubrik(ctx, tx, rubrikID, skor); err != nil {
		return nil, err
	}

	// Ambil skor lama untuk audit log
	nilaiLama := ambilSkorPenilaian(ctx, tx, penugasanID)

	// Ubah hanya catatan/skornya tanpa reset dikirim_pada jika status penilaian sebelumnya sudah 'dikirim'
	var penilaianID int64
	var statusPenilaian string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO penilaian (penugasan_id, catatan, status, diubah_pada)
		VALUES ($1, $2, 'draf', now())
		ON CONFLICT (penugasan_id) DO UPDATE
		SET catatan = EXCLUDED.catatan, diubah_pada = now()
		RETURNING id, status`, penugasanID, catatan).Scan(&penilaianID, &statusPenilaian)
	if err != nil {
		return nil, err
	}

	if err := upsertSkor(ctx, tx, penilaianID, skor); err != nil {
		return nil, err
	}

	// Proposal D4: bila penilaian yang diubah sudah berstatus 'dikirim',
	// hitung ulang nilai_total penilai dan hasil_komponen (nilai_gabungan & perlu_kalibrasi).
	if statusPenilaian == "dikirim" {
		if err := hitungUlangNilaiTx(ctx, tx, penugasanID, rubrikID, kodeKelompok, komponen); err != nil {
			return nil, err
		}
	}

	if err := CatatAudit(ctx, tx, EntriAudit{
		Aktor:        aktor,
		Aksi:         "SKOR_DISIMPAN",
		KodeKelompok: kodeKelompok,
		Komponen:     komponen,
		NilaiLama:    nilaiLama,
		NilaiBaru:    ambilSkorPenilaian(ctx, tx, penugasanID), // seluruh skor, bukan hanya yang dikirim
	}); err != nil {
		return nil, err
	}

	detail, err := getPenilaianDetail(ctx, tx, penugasanID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return detail, nil
}

func (r *penilaianRepo) KirimPenilaianTx(ctx context.Context, penugasanID int64, aktor string, catatan *string, skor []SkorItem) (*PenilaianDetail, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var penilai, kodeKelompok, komponen string
	var rubrikID int64
	err = tx.QueryRowContext(ctx, `
		SELECT p.penilai, p.kode_kelompok, p.komponen, km.rubrik_id
		FROM penugasan p
		JOIN komponen km ON km.kode = p.komponen
		WHERE p.id = $1`, penugasanID).Scan(&penilai, &kodeKelompok, &komponen, &rubrikID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTidakDitemukan
	}
	if err != nil {
		return nil, err
	}
	if penilai != aktor {
		return nil, ErrBukanMilik
	}

	// Kunci baris hasil_komponen (urutan kunci konsisten untuk mencegah deadlock)
	statusKomp, err := kunciHasil(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	if statusKomp != "berjalan" {
		return nil, ErrNilaiTerkunci
	}

	// Kunci rubrik agar versi rubrik tidak diubah setelah dipakai menilai
	if _, err := tx.ExecContext(ctx,
		`UPDATE rubrik SET terkunci = TRUE WHERE id = $1 AND terkunci = FALSE`, rubrikID); err != nil {
		return nil, err
	}

	nilaiLama := ambilSkorPenilaian(ctx, tx, penugasanID)

	// Validasi dan upsert jika skor/catatan dikirim di body
	if len(skor) > 0 {
		if err := validasiKriteriaMilikRubrik(ctx, tx, rubrikID, skor); err != nil {
			return nil, err
		}
		// catatan nil (field tidak dikirim) mempertahankan catatan draf. COALESCE juga perlu di
		// VALUES: kolomnya NOT NULL dan diperiksa sebelum ON CONFLICT.
		var penilaianID int64
		err = tx.QueryRowContext(ctx, `
			INSERT INTO penilaian (penugasan_id, catatan, status, dikirim_pada, diubah_pada)
			VALUES ($1, COALESCE($2::text, ''), 'dikirim', now(), now())
			ON CONFLICT (penugasan_id) DO UPDATE
			SET catatan = COALESCE($2::text, penilaian.catatan),
			    status = 'dikirim',
			    dikirim_pada = COALESCE(penilaian.dikirim_pada, now()),
			    diubah_pada = now()
			RETURNING id`, penugasanID, catatan).Scan(&penilaianID)
		if err != nil {
			return nil, err
		}
		if err := upsertSkor(ctx, tx, penilaianID, skor); err != nil {
			return nil, err
		}
	} else {
		// Body kosong, kirim draf yang sudah ada (harus ada penilaian)
		var penilaianID int64
		err = tx.QueryRowContext(ctx, `
			UPDATE penilaian
			SET status = 'dikirim',
			    dikirim_pada = COALESCE(dikirim_pada, now()),
			    diubah_pada = now(),
			    catatan = COALESCE($2, catatan)
			WHERE penugasan_id = $1
			RETURNING id`, penugasanID, catatan).Scan(&penilaianID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSkorBelumLengkap
		}
		if err != nil {
			return nil, err
		}
	}

	// Memastikan semua kriteria rubrik sudah punya skor pada penilaian
	var jmlKriteria, jmlSkor int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM kriteria WHERE rubrik_id = $1`, rubrikID).Scan(&jmlKriteria); err != nil {
		return nil, err
	}
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM skor s
		JOIN penilaian pn ON pn.id = s.penilaian_id
		WHERE pn.penugasan_id = $1`, penugasanID).Scan(&jmlSkor); err != nil {
		return nil, err
	}
	if jmlSkor < jmlKriteria {
		return nil, ErrSkorBelumLengkap
	}

	// Hitung nilai_total penilai + nilai_gabungan & kalibrasi komponen dalam transaksi yang sama
	if err := hitungUlangNilaiTx(ctx, tx, penugasanID, rubrikID, kodeKelompok, komponen); err != nil {
		return nil, err
	}

	// Catat jejak audit
	nilaiBaru := ambilSkorPenilaian(ctx, tx, penugasanID)
	if err := CatatAudit(ctx, tx, EntriAudit{
		Aktor:        aktor,
		Aksi:         "SKOR_DIKIRIM",
		KodeKelompok: kodeKelompok,
		Komponen:     komponen,
		NilaiLama:    nilaiLama,
		NilaiBaru:    nilaiBaru,
	}); err != nil {
		return nil, err
	}

	detail, err := getPenilaianDetail(ctx, tx, penugasanID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return detail, nil
}

// hitungUlangNilaiTx menghitung ulang nilai_total satu penilai di tabel penugasan serta nilai_gabungan dan perlu_kalibrasi di tabel hasil_komponen.
func hitungUlangNilaiTx(ctx context.Context, tx *sql.Tx, penugasanID, rubrikID int64, kodeKelompok, komponen string) error {
	kriteriaDomain, err := ambilKriteriaDomain(ctx, tx, rubrikID)
	if err != nil {
		return err
	}
	skorPenilai, err := ambilSkorPenilaiMap(ctx, tx, penugasanID)
	if err != nil {
		return err
	}
	totalPenilai, err := domain.HitungTotalPenilai(kriteriaDomain, skorPenilai)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE penugasan SET nilai_total = $1::numeric WHERE id = $2`,
		domain.BulatDuaDesimal(totalPenilai), penugasanID); err != nil {
		return err
	}

	penilaianDomain, err := ambilSemuaPenilaianTerkirim(ctx, tx, kodeKelompok, komponen)
	if err != nil {
		return err
	}
	hasil, err := domain.HitungGabungan(kriteriaDomain, penilaianDomain)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE hasil_komponen
		SET nilai_gabungan = $1::numeric, perlu_kalibrasi = $2, diubah_pada = now()
		WHERE kode_kelompok = $3 AND komponen = $4`,
		domain.BulatDuaDesimal(hasil.NilaiGabungan), hasil.PerluKalibrasi, kodeKelompok, komponen)
	return err
}

func ambilSkorPenilaiMap(ctx context.Context, tx *sql.Tx, penugasanID int64) (map[int64]int, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT s.kriteria_id, s.nilai
		FROM skor s
		JOIN penilaian pn ON pn.id = s.penilaian_id
		WHERE pn.penugasan_id = $1`, penugasanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := make(map[int64]int)
	for rows.Next() {
		var kID int64
		var nilai int
		if err := rows.Scan(&kID, &nilai); err != nil {
			return nil, err
		}
		m[kID] = nilai
	}
	return m, rows.Err()
}

func validasiKriteriaMilikRubrik(ctx context.Context, tx *sql.Tx, rubrikID int64, skor []SkorItem) error {
	if len(skor) == 0 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM kriteria WHERE rubrik_id = $1`, rubrikID)
	if err != nil {
		return err
	}
	defer rows.Close()

	valid := make(map[int64]bool)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		valid[id] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, s := range skor {
		if !valid[s.KriteriaID] {
			return ErrKriteriaTidakCocok
		}
	}
	return nil
}

func upsertSkor(ctx context.Context, tx *sql.Tx, penilaianID int64, skor []SkorItem) error {
	for _, s := range skor {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO skor (penilaian_id, kriteria_id, nilai)
			VALUES ($1, $2, $3)
			ON CONFLICT (penilaian_id, kriteria_id) DO UPDATE
			SET nilai = EXCLUDED.nilai`, penilaianID, s.KriteriaID, s.Nilai); err != nil {
			return err
		}
	}
	return nil
}

func ambilKriteriaDomain(ctx context.Context, tx *sql.Tx, rubrikID int64) ([]domain.Kriteria, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id, bobot FROM kriteria WHERE rubrik_id = $1 ORDER BY id ASC`, rubrikID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Kriteria
	for rows.Next() {
		var k domain.Kriteria
		if err := rows.Scan(&k.ID, &k.Bobot); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func ambilSemuaPenilaianTerkirim(ctx context.Context, tx *sql.Tx, kodeKelompok, komponen string) ([]domain.Penilaian, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT pg.penilai, s.kriteria_id, s.nilai
		FROM penugasan pg
		JOIN penilaian pn ON pn.penugasan_id = pg.id
		JOIN skor s ON s.penilaian_id = pn.id
		WHERE pg.kode_kelompok = $1 AND pg.komponen = $2 AND pn.status = 'dikirim'
		ORDER BY pg.penilai ASC`, kodeKelompok, komponen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byPenilai := make(map[string]map[int64]int)
	var urutan []string
	for rows.Next() {
		var penilai string
		var kID int64
		var nilai int
		if err := rows.Scan(&penilai, &kID, &nilai); err != nil {
			return nil, err
		}
		if _, ada := byPenilai[penilai]; !ada {
			byPenilai[penilai] = make(map[int64]int)
			urutan = append(urutan, penilai)
		}
		byPenilai[penilai][kID] = nilai
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]domain.Penilaian, 0, len(urutan))
	for _, penilai := range urutan {
		out = append(out, domain.Penilaian{Penilai: penilai, Skor: byPenilai[penilai]})
	}
	return out, nil
}

func ambilSkorPenilaian(ctx context.Context, tx *sql.Tx, penugasanID int64) any {
	rows, err := tx.QueryContext(ctx, `
		SELECT s.kriteria_id, s.nilai
		FROM skor s
		JOIN penilaian pn ON pn.id = s.penilaian_id
		WHERE pn.penugasan_id = $1 ORDER BY s.kriteria_id ASC`, penugasanID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var list []SkorItem
	for rows.Next() {
		var s SkorItem
		if err := rows.Scan(&s.KriteriaID, &s.Nilai); err != nil {
			return nil
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil
	}
	if len(list) == 0 {
		return nil
	}
	return list
}
