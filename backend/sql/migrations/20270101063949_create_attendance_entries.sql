-- +goose Up
CREATE TABLE attendance_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    employee_id UUID NOT NULL REFERENCES employees(id),
    clock_in_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    clock_out_at TIMESTAMPTZ,

    CONSTRAINT attendance_entries_valid_time
        CHECK (clock_out_at > clock_in_at)
);

CREATE UNIQUE INDEX attendance_entries_one_open_per_employee
    ON attendance_entries (employee_id)
    WHERE clock_out_at IS NULL;

CREATE INDEX attendance_entries_employee_clock_in_idx
    ON attendance_entries (employee_id, clock_in_at);

GRANT SELECT, INSERT, UPDATE ON attendance_entries TO attendance;

-- +goose Down
DROP TABLE attendance_entries;
