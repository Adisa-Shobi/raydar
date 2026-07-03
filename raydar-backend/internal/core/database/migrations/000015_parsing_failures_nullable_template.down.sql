DELETE FROM parsing_failures WHERE template_id IS NULL;
ALTER TABLE parsing_failures ALTER COLUMN template_id SET NOT NULL;
