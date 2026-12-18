-- Migration: Add error_code column to audit_logs
ALTER TABLE audit_logs ADD COLUMN error_code TEXT;
