-- Migration 007: urgensi + gejala untuk pengajuan eksternal.
-- urgency: NORMAL | MENDESAK | KRITIS (diisi pemohon, bisa disesuaikan SPV)
-- symptoms: narasi gejala/keluhan (diisi pemohon, melengkapi description)
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS urgency VARCHAR(20) NOT NULL DEFAULT 'NORMAL';
ALTER TABLE public_request ADD COLUMN IF NOT EXISTS symptoms TEXT;
