-- The list sorts by a column and then by id, in the same direction for both.
-- InnoDB ends every index with an ascending id, so "score DESC" ends with "id ASC"
-- and cannot return that order. An ascending index can, when MySQL reads it backwards.
ALTER TABLE contents
    DROP INDEX idx_score,
    ADD INDEX idx_score (score);

-- An index on the first 255 characters cannot sort by title.
ALTER TABLE contents
    DROP INDEX idx_title,
    ADD INDEX idx_title (title);
