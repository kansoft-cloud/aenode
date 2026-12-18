-- Drop description from rules and scenes, and add resume_delay_sec to scenes
ALTER TABLE rules DROP COLUMN description;
ALTER TABLE scenes DROP COLUMN description;
ALTER TABLE scenes ADD COLUMN resume_delay_sec INTEGER NOT NULL DEFAULT 60;
