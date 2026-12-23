-- A problem-report reader key ends with its maker's administrator role (#685): a key made by an administrator who is
-- demoted, disabled or deleted is deleted, so promoting or enabling them again does not bring it back.
CREATE TRIGGER problem_report_keys_maker_left AFTER UPDATE OF admin, disabled_at ON users
WHEN NEW.admin = 0 OR NEW.disabled_at IS NOT NULL
BEGIN
    DELETE FROM problem_report_keys WHERE created_by = NEW.id;
END;

CREATE TRIGGER problem_report_keys_maker_deleted BEFORE DELETE ON users
BEGIN
    DELETE FROM problem_report_keys WHERE created_by = OLD.id;
END;

-- Keys whose maker already left.
DELETE FROM problem_report_keys
WHERE created_by IS NULL
   OR created_by NOT IN (SELECT id FROM users WHERE admin = 1 AND disabled_at IS NULL);
