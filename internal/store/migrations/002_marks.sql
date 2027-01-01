-- When a play was paused, went on or skipped: a list of
-- [unix second, second of the title, 1 playing or 0 stopped].
ALTER TABLE plays ADD COLUMN marks jsonb NOT NULL DEFAULT '[]';
