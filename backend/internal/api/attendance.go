package api

import (
	"context"
	"errors"

	"github.com/fforev/attendance/backend/internal/attendance"
)

func (h *Handlers) ClockIn(
	ctx context.Context,
	_ ClockInRequestObject,
) (ClockInResponseObject, error) {
	e, err := currentEmployee(ctx)
	if err != nil {
		return nil, err
	}

	entry, err := h.attendance.ClockIn(ctx, e.ID)
	if errors.Is(err, attendance.ErrAlreadyClockedIn) {
		return ClockIn409JSONResponse{
			Code:    "already_clocked_in",
			Message: "Already clocked in.",
		}, nil
	}
	if err != nil {
		return nil, err
	}

	return ClockIn201JSONResponse(toAttendanceEntry(entry)), nil
}

func (h *Handlers) ClockOut(
	ctx context.Context,
	_ ClockOutRequestObject,
) (ClockOutResponseObject, error) {
	e, err := currentEmployee(ctx)
	if err != nil {
		return nil, err
	}

	entry, err := h.attendance.ClockOut(ctx, e.ID)
	if errors.Is(err, attendance.ErrNotClockedIn) {
		return ClockOut409JSONResponse{
			Code:    "not_clocked_in",
			Message: "Not clocked in.",
		}, nil
	}
	if err != nil {
		return nil, err
	}

	return ClockOut200JSONResponse(toAttendanceEntry(entry)), nil
}

func (h *Handlers) GetAttendanceStatus(
	ctx context.Context,
	_ GetAttendanceStatusRequestObject,
) (GetAttendanceStatusResponseObject, error) {
	e, err := currentEmployee(ctx)
	if err != nil {
		return nil, err
	}

	entry, err := h.attendance.CurrentEntry(ctx, e.ID)
	if err != nil {
		return nil, err
	}

	var response GetAttendanceStatus200JSONResponse
	if entry != nil {
		current := toAttendanceEntry(*entry)
		response.CurrentEntry = &current
	}

	return response, nil
}

func (h *Handlers) GetMonthlyAttendance(
	ctx context.Context,
	request GetMonthlyAttendanceRequestObject,
) (GetMonthlyAttendanceResponseObject, error) {
	e, err := currentEmployee(ctx)
	if err != nil {
		return nil, err
	}

	history, err := h.attendance.MonthlyHistory(ctx, e.ID, request.Params.Month)
	if errors.Is(err, attendance.ErrInvalidMonth) {
		return GetMonthlyAttendance400JSONResponse{
			Code:    "invalid_month",
			Message: "Month must be in YYYY-MM format.",
		}, nil
	}
	if err != nil {
		return nil, err
	}

	entries := make([]AttendanceEntry, len(history.Entries))
	for i, entry := range history.Entries {
		entries[i] = toAttendanceEntry(entry)
	}

	return GetMonthlyAttendance200JSONResponse{
		Month:        history.Month,
		TotalSeconds: history.TotalSeconds,
		Entries:      entries,
	}, nil
}

func toAttendanceEntry(entry attendance.Entry) AttendanceEntry {
	return AttendanceEntry{
		ID:         entry.ID,
		EmployeeID: entry.EmployeeID,
		ClockInAt:  entry.ClockInAt,
		ClockOutAt: entry.ClockOutAt,
	}
}
