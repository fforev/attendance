package api

import (
	"context"

	"github.com/oapi-codegen/runtime/types"
)

func (h *Handlers) GetMe(
	ctx context.Context,
	_ GetMeRequestObject,
) (GetMeResponseObject, error) {
	e, err := currentEmployee(ctx)
	if err != nil {
		return nil, err
	}

	return GetMe200JSONResponse{
		ID:       e.ID,
		Username: e.Username,
		Email:    types.Email(e.Email),
		FullName: e.FullName,
		Role:     Role(e.Role),
	}, nil
}
