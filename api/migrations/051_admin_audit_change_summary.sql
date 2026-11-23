SET LOCAL lock_timeout = '3s';
ALTER TABLE audit_entries ADD COLUMN change_summary jsonb;
