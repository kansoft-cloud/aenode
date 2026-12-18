-- Migration: Add condition_logic and per-condition schedule_states_json to automation rules
ALTER TABLE rules ADD COLUMN condition_logic TEXT NOT NULL DEFAULT 'and';
ALTER TABLE rules ADD COLUMN schedule_states_json TEXT NOT NULL DEFAULT '{}';
