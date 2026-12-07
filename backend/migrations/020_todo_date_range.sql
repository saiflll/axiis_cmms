-- Migrasi 020: Rentang tanggal untuk To Do List.
-- Todo sebelumnya hanya punya satu tanggal (due_date). Sekarang todo bisa
-- punya rentang hari (start_date s/d end_date) agar tampil sebagai "line"
-- di kalender, sama seperti Work Order.
ALTER TABLE todo_list ADD COLUMN IF NOT EXISTS start_date DATE;
ALTER TABLE todo_list ADD COLUMN IF NOT EXISTS end_date DATE;

-- Backfill: todo lama tanpa rentang -> pakai due_date sebagai tanggal mulai.
UPDATE todo_list
SET start_date = due_date
WHERE start_date IS NULL AND due_date IS NOT NULL;

-- Backfill: end_date = start_date (satu hari) bila belum ada.
UPDATE todo_list
SET end_date = start_date
WHERE end_date IS NULL AND start_date IS NOT NULL;

-- Indeks pendukung pencarian per rentang tanggal.
CREATE INDEX IF NOT EXISTS idx_todo_dates ON todo_list(start_date, end_date);
