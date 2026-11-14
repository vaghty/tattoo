-- Agent access remains in the independent staff realm. Preserve every existing
-- role; permissions and per-agent scope are explicit application boundaries.
ALTER TABLE admin_staff DROP CONSTRAINT admin_staff_role_check;
ALTER TABLE admin_staff ADD CONSTRAINT admin_staff_role_check
 CHECK(role IN ('support','operations','verification','finance','trust','growth','analyst','auditor','super_admin','marketing_agent'));
