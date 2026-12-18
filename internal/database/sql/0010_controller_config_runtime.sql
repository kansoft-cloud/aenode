-- Add runtime_json to controller_configs for compiled minimal ESP runtime payload
ALTER TABLE controller_configs ADD COLUMN runtime_json TEXT;
