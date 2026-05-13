package handler

import (
	"encoding/json"
	"net/http"

	"github.com/BrajK111/sw-services/internal/domain/dto"
	apperrors "github.com/BrajK111/sw-services/internal/domain/errors"
	"github.com/BrajK111/sw-services/internal/service"
	httpresponse "github.com/BrajK111/sw-services/internal/transport/http/response"
	"github.com/BrajK111/sw-services/internal/validator"
)

type SewerageHandler struct {
	service service.SewerageService
}

func NewSewerageHandler(
	service service.SewerageService,
) *SewerageHandler {
	return &SewerageHandler{
		service: service,
	}
}

func (h *SewerageHandler) CreateConnection(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {
		httpresponse.WriteJSON(
			w,
			http.StatusMethodNotAllowed,
			apperrors.ErrorResponse{
				Code:    "METHOD_NOT_ALLOWED",
				Message: "Only POST method is allowed",
			},
		)
		return
	}

	var request dto.CreateConnectionRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		httpresponse.WriteJSON(
			w,
			http.StatusBadRequest,
			apperrors.ErrorResponse{
				Code:    "INVALID_REQUEST",
				Message: "Invalid request body",
			},
		)
		return
	}

	err = validator.ValidateCreateRequest(request)
	if err != nil {
		httpresponse.WriteJSON(
			w,
			http.StatusBadRequest,
			apperrors.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		)
		return
	}

	response, err := h.service.CreateConnection(request)
	if err != nil {
		httpresponse.WriteJSON(
			w,
			http.StatusInternalServerError,
			apperrors.ErrorResponse{
				Code:    "INTERNAL_ERROR",
				Message: err.Error(),
			},
		)
		return
	}

	httpresponse.WriteJSON(
		w,
		http.StatusOK,
		response,
	)
}

func (h *SewerageHandler) SearchConnection(
	w http.ResponseWriter,
	r *http.Request,
) {

	if r.Method != http.MethodPost {
		httpresponse.WriteJSON(
			w,
			http.StatusMethodNotAllowed,
			apperrors.ErrorResponse{
				Code:    "METHOD_NOT_ALLOWED",
				Message: "Only POST method is allowed",
			},
		)
		return
	}

	tenantID := r.URL.Query().Get("tenantId")
	applicationNumber := r.URL.Query().Get("applicationNumber")

	err := validator.ValidateSearchRequest(tenantID)
	if err != nil {
		httpresponse.WriteJSON(
			w,
			http.StatusBadRequest,
			apperrors.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		)
		return
	}

	response, err := h.service.SearchConnection(
		tenantID,
		applicationNumber,
	)
	if err != nil {
		httpresponse.WriteJSON(
			w,
			http.StatusInternalServerError,
			apperrors.ErrorResponse{
				Code:    "INTERNAL_ERROR",
				Message: err.Error(),
			},
		)
		return
	}

	httpresponse.WriteJSON(
		w,
		http.StatusOK,
		response,
	)
}
