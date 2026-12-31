package api

import (
	"context"
	"errors"

	"github.com/oapi-codegen/runtime/types"

	"github.com/fforev/attendance/backend/internal/auth"
)

func (h *Handlers) GetMe(
	ctx context.Context,
	_ GetMeRequestObject,
) (GetMeResponseObject, error) {
	e, ok := auth.EmployeeFromContext(ctx)
	if !ok {
		return nil, errors.New("missing employee in request context")
	}

	return GetMe200JSONResponse{
		ID:       e.ID,
		Username: e.Username,
		Email:    types.Email(e.Email),
		FullName: e.FullName,
		Role:     Role(e.Role),
	}, nil
}
