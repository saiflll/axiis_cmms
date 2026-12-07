-- Migrasi 022: Kategori agenda pada To Do.
--   INTERNAL    -> Agenda Internal (hijau muda)
--   WORK_ORDER  -> Agenda Work Order (jingga muda)
ALTER TABLE todo_list ADD COLUMN IF NOT EXISTS category VARCHAR(20) NOT NULL DEFAULT 'INTERNAL';

-- Backfill: agenda yang terkait Work Order (memiliki issue) ditandai WORK_ORDER.
UPDATE todo_list SET category = 'WORK_ORDER' WHERE issue_id IS NOT NULL;
