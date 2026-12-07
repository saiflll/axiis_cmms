// Package pillars mendefinisikan 6 Pilar Pekerjaan CMMS (canonical work
// order types) beserta aturanestima, warna, dan hak pengajuannya.
//
// 6 Pilar:
//  1. PREVENTIVE   — Preventive Maintenance (Terjadwal)
//  2. CORRECTIVE  — Corrective Maintenance (Perbaikan)
//  3. SUPPORT     — Technical Support (Bantuan Teknis)
//  4. FABRICATION — Fabrication & Modification (Pembuatan/Modifikasi)
//  5. IMPROVISASI — Improvement & Kaizen (Perbaikan Proses)
//  6. INSPECTION  — Inspection & Calibration (Pemeriksaan & Kalibrasi)
//
// Catatan: tipe lama "MAINTENANCE" dihapus karena sudah diwakili oleh
// PREVENTIVE (perawatan terjadwal) dan INSPECTION (pemeriksaan berkala).
package pillars

import "strings"

// Pillar adalah tipe pekerjaan kanonik.
type Pillar struct {
	// Code adalah nilai kanonik yang disimpan di work_order.wo_type.
	Code string `json:"code"`
	// Key adalah nama pendek untuk filter/URL (lowercase).
	Key string `json:"key"`
	// Name adalah nama lengkap dalam Bahasa Indonesia.
	Name string `json:"name"`
	// Short adalah nama ringkas untuk badge.
	Short string `json:"short"`
	// Description menjelaskan cakupan pekerjaan.
	Description string `json:"description"`
	// Examples berisi contoh pekerjaan.
	Examples []string `json:"examples"`
	// Color adalah warna signature (hex) untuk line/bar kalender & badge.
	Color string `json:"color"`
	// Submittable menandai apakah departemen lain boleh mengajukan.
	Submittable bool `json:"submittable"`
	// Owner adalah pengelola utama.
	Owner string `json:"owner"`
	// Note adalah catatan tata kelola.
	Note string `json:"note"`
}

// All adalah daftar lengkap 6 Pilar.
var All = []Pillar{
	{
		Code:        "PREVENTIVE",
		Key:         "preventive",
		Name:        "Preventive Maintenance",
		Short:       "PM",
		Description: "Pemeliharaan rutin terjadwal untuk mencegah kerusakan.",
		Examples: []string{
			"Inspeksi panel",
			"Pelumasan & pembersihan",
			"Kalibrasi berkala",
		},
		Color:       "#F97316", // jingga
		Submittable: false,
		Owner:       "Engineering / Maintenance",
		Note:        "Departemen lain boleh mengusulkan pemeriksaan, tetapi rencana dibuat Engineering.",
	},
	{
		Code:        "CORRECTIVE",
		Key:         "corrective",
		Name:        "Corrective Maintenance",
		Short:       "CM",
		Description: "Tindakan korektif untuk kerusakan, malfungsi, atau temuan.",
		Examples: []string{
			"Mesin breakdown",
			"Sensor rusak",
			"Motor bermasalah",
			"Perbaikan panel",
		},
		Color:       "#EF4444", // merah
		Submittable: true,
		Owner:       "Engineering / Maintenance",
		Note:        "Departemen lain boleh mengajukan langsung.",
	},
	{
		Code:        "SUPPORT",
		Key:         "support",
		Name:        "Technical Support",
		Short:       "TS",
		Description: "Bantuan teknis yang tidak selalu memerlukan perbaikan aset.",
		Examples: []string{
			"Troubleshooting",
			"Pengecekan program PLC",
			"Analisis komunikasi perangkat",
			"Konfigurasi sensor",
		},
		Color:       "#3B82F6", // biru
		Submittable: true,
		Owner:       "Engineering / Maintenance / IT",
		Note:        "Dikelola sesuai jenis masalahnya.",
	},
	{
		Code:        "FABRICATION",
		Key:         "fabrication",
		Name:        "Fabrication & Modification",
		Short:       "FAB",
		Description: "Pembuatan baru atau perubahan fisik dan teknis pada peralatan.",
		Examples: []string{
			"Bracket sensor",
			"Dudukan panel",
			"Pelindung mesin",
			"Modifikasi jalur kabel",
			"Pembuatan jig",
		},
		Color:       "#8B5CF6", // ungu
		Submittable: true,
		Owner:       "Engineering",
		Note:        "Diusulkan oleh departemen lain, dikerjakan Engineering.",
	},
	{
		Code:        "IMPROVISASI",
		Key:         "improvisasi",
		Name:        "Improvement & Kaizen",
		Short:       "IMP",
		Description: "Pekerjaan untuk meningkatkan efisiensi, keandalan, keselamatan, atau kualitas proses.",
		Examples: []string{
			"Otomasi proses manual",
			"Penambahan sensor",
			"Pengurangan downtime",
			"Peningkatan sistem monitoring",
		},
		Color:       "#22C55E", // hijau
		Submittable: true,
		Owner:       "Engineering bersama departemen pemohon",
		Note:        "Dikerjakan bersama dengan pemohon.",
	},
	{
		Code:        "INSPECTION",
		Key:         "inspection",
		Name:        "Inspection & Calibration",
		Short:       "IC",
		Description: "Pemeriksaan kondisi aset dan verifikasi akurasi alat ukur.",
		Examples: []string{
			"Pengecekan timbangan",
			"Verifikasi sensor suhu",
			"Pemeriksaan keselamatan mesin",
			"Inspeksi kondisi peralatan",
		},
		Color:       "#14B8A6", // teal
		Submittable: true,
		Owner:       "Engineering / Maintenance / tim berwenang",
		Note:        "Dapat terjadwal maupun atas permintaan.",
	},
}

// alias memetakan penamaan lama/alternatif ke kode kanonik.
// Tipe "MAINTENANCE" sengaja dipetakan ke PREVENTIVE karena perawatannya
// berkala; korektifnya memakai CORRECTIVE, pemeriksaan/kalibrasi memakai INSPECTION.
var alias = map[string]string{
	"PREVENTIVE":  "PREVENTIVE",
	"PREVENTIF":   "PREVENTIVE",
	"PM":          "PREVENTIVE",
	"MAINTENANCE": "PREVENTIVE",
	"CORRECTIVE":  "CORRECTIVE",
	"KOREKTIF":    "CORRECTIVE",
	"SUPPORT":     "SUPPORT",
	"TECHSUPPORT": "SUPPORT",
	"TS":          "SUPPORT",
	"FABRICATION": "FABRICATION",
	"FABRIKASI":   "FABRICATION",
	"FAB":         "FABRICATION",
	"IMPROVISASI": "IMPROVISASI",
	"IMPROVEMENT": "IMPROVISASI",
	"KAIZEN":      "IMPROVISASI",
	"IMP":         "IMPROVISASI",
	"INSPECTION":  "INSPECTION",
	"INSPEKSI":    "INSPECTION",
	"IC":          "INSPECTION",
	"CALIBRATION": "INSPECTION",
	"KALIBRASI":   "INSPECTION",
}

// Normalize mengembalikan kode kanonik dari berbagai penamaan.
// Alias yang tak dikenal dipetakan ke CORRECTIVE (default perbaikan).
func Normalize(raw string) string {
	k := strings.ToUpper(strings.TrimSpace(raw))
	if k == "" {
		return "CORRECTIVE"
	}
	if c, ok := alias[k]; ok {
		return c
	}
	// Cocokkan sebagian, mis. "WO CORRECTIVE - AC Rusak" atau "FABRIKASI".
	for a, c := range alias {
		if len(a) >= 4 && strings.Contains(k, a) {
			return c
		}
	}
	return "CORRECTIVE"
}

// Get mengembalikan pilar berdasarkan kode (kanonik maupun alias).
func Get(raw string) (Pillar, bool) {
	code := Normalize(raw)
	for _, p := range All {
		if p.Code == code {
			return p, true
		}
	}
	return All[1], false
}

// Color mengembalikan warna signature sebuah pilar.
func Color(raw string) string {
	if p, ok := Get(raw); ok {
		return p.Color
	}
	return All[1].Color
}

// Codes mengembalikan daftar kode kanonik.
func Codes() []string {
	out := make([]string, 0, len(All))
	for _, p := range All {
		out = append(out, p.Code)
	}
	return out
}

// IsValid menandai apakah nilai adalah kode pilar kanonik.
func IsValid(raw string) bool {
	code := strings.ToUpper(strings.TrimSpace(raw))
	for _, p := range All {
		if p.Code == code {
			return true
		}
	}
	return false
}
