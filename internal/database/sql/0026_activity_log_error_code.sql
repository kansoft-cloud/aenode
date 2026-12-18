-- Migration: Add error_code column to activity_logs
ALTER TABLE activity_logs ADD COLUMN error_code TEXT;
