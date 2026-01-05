package v1

import (
	"net/http"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/dto"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/render"
	"github.com/go-chi/chi/v5"
)

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	input := dto.GetByIdInput{
		ID: chi.URLParam(r, "id"),
	}

	output, err := h.service.GetById(ctx, input)
	if err != nil {
		render.Error(w, err, http.StatusBadRequest, "request failed")

		return
	}

	render.JSON(w, output, http.StatusOK)
}
