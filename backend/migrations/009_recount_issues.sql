-- +goose Up
-- Retried event ids used to increment issues.count without storing a second row.
UPDATE issues AS i
SET
  count = sub.n,
  count_in_current_release = sub.current_n
FROM (
  SELECT
    i2.id,
    count(e.id) AS n,
    count(e.id) FILTER (WHERE e.release IS NOT DISTINCT FROM i2.last_release) AS current_n
  FROM issues i2
  LEFT JOIN events e ON e.issue_id = i2.id
  GROUP BY i2.id
) AS sub
WHERE i.id = sub.id;

-- +goose Down
-- Previous inflated counts are not recoverable.
UPDATE issues SET count = count WHERE false;
