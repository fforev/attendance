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
