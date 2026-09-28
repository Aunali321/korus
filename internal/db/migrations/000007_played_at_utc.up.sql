-- The history endpoint wrote played_at as RFC3339 with the server's local
-- offset, while every period query compares against UTC "YYYY-MM-DD HH:MM:SS".
-- strftime parses the offset and rewrites each row in that one format.
UPDATE play_history
SET played_at = strftime('%Y-%m-%d %H:%M:%S', played_at)
WHERE played_at LIKE '%T%';
