-- Trigger to clean up devices' primary IO point references when an IO point is deleted
CREATE TRIGGER IF NOT EXISTS trg_io_points_on_delete_devices_primary_points
AFTER DELETE ON io_points
FOR EACH ROW
BEGIN
    UPDATE devices SET primary_command_io_point_id = NULL WHERE primary_command_io_point_id = OLD.id;
    UPDATE devices SET primary_feedback_io_point_id = NULL WHERE primary_feedback_io_point_id = OLD.id;
END;

CREATE INDEX IF NOT EXISTS idx_devices_primary_command ON devices(primary_command_io_point_id);
CREATE INDEX IF NOT EXISTS idx_devices_primary_feedback ON devices(primary_feedback_io_point_id);
