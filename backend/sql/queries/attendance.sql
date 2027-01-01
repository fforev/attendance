-- name: ClockIn :one
INSERT INTO attendance_entries (employee_id)
VALUES ($1)
ON CONFLICT (employee_id) WHERE clock_out_at IS NULL
DO NOTHING
RETURNING *;

-- name: ClockOut :one
UPDATE attendance_entries
SET clock_out_at = now()
WHERE employee_id = $1
  AND clock_out_at IS NULL
RETURNING *;

-- name: GetOpenAttendanceEntry :one
SELECT *
FROM attendance_entries
WHERE employee_id = $1
  AND clock_out_at IS NULL;

-- name: ListAttendanceEntries :many
SELECT *
FROM attendance_entries
WHERE employee_id = sqlc.arg(employee_id)
  AND clock_in_at >= sqlc.arg(start_at)
  AND clock_in_at < sqlc.arg(end_at)
ORDER BY clock_in_at DESC, id DESC;
