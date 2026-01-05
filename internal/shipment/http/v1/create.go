package v1

import (
	"encoding/json"
	"net/http"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/dto"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/render"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	input := dto.CreateInput{}

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		render.Error(w, err, http.StatusBadRequest, "error decoding body")

		return
	}

	output, err := h.service.Create(ctx, input)
	if err != nil {
		render.Error(w, err, http.StatusBadRequest, "request failed")

		return
	}

	render.JSON(w, output, http.StatusCreated)
}
