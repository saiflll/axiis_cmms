// Package scheduler: PM scheduler otomatis (berbasis waktu).
// Setiap interval, cek preventive_maintenance yang jatuh tempo (due_date <= now)
// dan belum punya WO terbuka, lalu buat WO otomatis dengan wo_source='PM',
// wo_type='PREVENTIVE', melalui DRAFT(4) -> APPROVED(5).
//
// KEBIJAKAN JADWAL (eksplisit): due_date dimajukan dari JADWAL LAMA
// (due_date + frequency_days), BUKAN dari tanggal eksekusi aktual.
// Artinya PM yang telat dikerjakan tidak menggeser jadwal periodik berikutnya.
// Untuk menggeser berbasis eksekusi, ubah trigger manual per-PM.
//
// Anti-duplikat berlapis:
//  1. pg_try_advisory_lock: aman bila dijalankan lebih dari satu instance.
//  2. Skip PM yang masih punya WO terbuka (status NOT IN 3,9,10,11).
//  3. due_date dimajukan sesuai frequency_days dalam transaksi yang sama
//     dengan pembuatan WO, sehingga putaran berikutnya tidak membuat WO lagi
//     sampai jadwal berikutnya tiba.
//
// Sinkron dengan meter trigger: PM berbasis meter ditangani oleh
// workordermetertrigger (edge detection via last_value/last_triggered_at),
// bukan scheduler ini. Keduanya menulis WO dengan wo_source yang sama ('PM')
// agar konsisten di laporan.
package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// advisoryLockKey: kunci tetap untuk scheduler PM (satu scheduler aktif dalam satu waktu).
const advisoryLockKey int64 = 841127

// Start menjalankan scheduler di background. Berhenti saat ctx dibatalkan.
func Start(ctx context.Context, db *pgxpool.Pool, interval time.Duration) {
	// Scheduler pembuat WO otomatis untuk PM dimatikan (Preventive tidak generate WO).
	log.Println("scheduler: PM auto-WO dinonaktifkan (Preventive berdiri sendiri tanpa generate WO)")
}

func runPMCheck(db *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Kunci advisory: bila instance lain sedang jalan, lewati putaran ini.
	var locked bool
	if err := db.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, advisoryLockKey).Scan(&locked); err != nil || !locked {
		log.Printf("scheduler: lock tidak didapat, lewati putaran ini")
		return
	}
	defer db.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLockKey)

	// Cari PM yang due_date-nya sudah lewat dan belum punya WO terbuka.
	// Status terbuka = selain COMPLETE(3), CLOSED(9), REJECTED(10), CANCELLED(11).
	rows, err := db.Query(ctx, `
		SELECT pm.id, pm.name, pm.description, pm.company_id, pm.created_by,
		       pm.asset_id, pm.location_id, pm.priority,
		       COALESCE(pm.frequency_days, 0)
		FROM preventive_maintenance pm
		WHERE pm.due_date IS NOT NULL AND pm.due_date <= NOW()
		  AND NOT EXISTS (
		    SELECT 1 FROM work_order wo
		    WHERE wo.parent_preventive_maintenance_id = pm.id
		      AND wo.status NOT IN (3, 9, 10, 11)
		  )
		LIMIT 50`)
	if err != nil {
		log.Printf("scheduler: query PM gagal: %v", err)
		return
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var id int64
		var name, desc string
		var companyID, createdBy, assetID, locationID *int64
		var priority *int
		var freqDays int
		if err := rows.Scan(&id, &name, &desc, &companyID, &createdBy,
			&assetID, &locationID, &priority, &freqDays); err != nil {
			continue
		}
		prio := 2 // MEDIUM default
		if priority != nil {
			prio = *priority
		}

		// Satu transaksi: buat WO + majukan due_date PM sesuai frekuensi.
		tx, err := db.Begin(ctx)
		if err != nil {
			log.Printf("scheduler: gagal mulai transaksi PM %d: %v", id, err)
			continue
		}
		var woID int64
		err = tx.QueryRow(ctx, `
			INSERT INTO work_order (title, description, status, priority, archived,
				parent_preventive_maintenance_id, created_by, created_at, updated_at,
				estimated_duration, required_signature, company_id,
				asset_id, location_id,
				wo_type, wo_source, pm_id)
			VALUES ($1, $2, 4, $3, false, $4, $5, NOW(), NOW(), 0, false, $6,
				$7, $8,
				'PREVENTIVE', 'PM', $4)
			RETURNING id`,
			"PM: "+name, desc, prio, id, createdBy, companyID,
			assetID, locationID).Scan(&woID)
		if err != nil {
			tx.Rollback(ctx)
			log.Printf("scheduler: gagal buat WO dari PM %d: %v", id, err)
			continue
		}
		// DRAFT(4) -> APPROVED(5): konsisten dengan alur WO baru, tulis history.
		if _, err := tx.Exec(ctx, `UPDATE work_order SET status=5, updated_at=NOW() WHERE id=$1`, woID); err != nil {
			tx.Rollback(ctx)
			log.Printf("scheduler: gagal approve WO %d: %v", woID, err)
			continue
		}
		_, _ = tx.Exec(ctx,
			`INSERT INTO wo_status_history (work_order_id, from_status, to_status, changed_by, note, created_at)
			 VALUES ($1, 4, 5, $2, 'Auto-approve WO preventive dari scheduler', NOW())`,
			woID, createdBy)
		if freqDays > 0 {
			if _, err := tx.Exec(ctx, `
				UPDATE preventive_maintenance
				SET due_date = due_date + make_interval(days => $2), updated_at = NOW()
				WHERE id = $1`, id, freqDays); err != nil {
				tx.Rollback(ctx)
				log.Printf("scheduler: gagal majukan due_date PM %d: %v", id, err)
				continue
			}
		}
		if err := tx.Commit(ctx); err != nil {
			log.Printf("scheduler: gagal commit PM %d: %v", id, err)
			continue
		}
		count++
		log.Printf("scheduler: WO %d dibuat dari PM %d (%s)", woID, id, name)
	}
	if count > 0 {
		log.Printf("scheduler: %d WO preventive dibuat", count)
	}
}
