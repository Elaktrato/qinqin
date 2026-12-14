-- Maintenance around an update (#380): which maintenance an update switched
-- on and what became of it. '' the update did not touch maintenance (it was
-- off-limits or already on), 'on' the update switched it on and has not
-- settled yet, 'ended' it was switched off again (the new version answered or
-- the provider refused), 'held' the update failed and maintenance stays on
-- for an administrator to check the server.
ALTER TABLE update_attempts ADD COLUMN maintenance TEXT NOT NULL DEFAULT ''
    CHECK (maintenance IN ('', 'on', 'ended', 'held'));
