package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/BrajK111/sw-services/internal/domain/dto"
	"github.com/BrajK111/sw-services/internal/service"
	"github.com/BrajK111/sw-services/internal/transport/http/response"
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

	var request dto.CreateSewerageConnectionRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {

		response.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST",
			"Invalid request payload",
		)

		return
	}

	err = validator.ValidateCreateConnection(request)
	if err != nil {

		response.WriteError(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			err.Error(),
		)

		return
	}

	applicationNumber, err :=
		h.service.CreateConnection(
			request.SewerageConnection,
		)

	if err != nil {

		response.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			err.Error(),
		)

		return
	}

	request.SewerageConnection.ApplicationNumber =
		applicationNumber

	if request.SewerageConnection.ConnectionHolders == nil {

		request.SewerageConnection.ConnectionHolders =
			[]dto.ConnectionHolder{}
	}

	if request.SewerageConnection.PlumberInfo == nil {

		request.SewerageConnection.PlumberInfo =
			[]dto.PlumberInfo{}
	}

	if request.SewerageConnection.RoadCuttingInfo == nil {

		request.SewerageConnection.RoadCuttingInfo =
			[]dto.RoadCuttingInfo{}
	}

	createResponse :=
		dto.CreateSewerageConnectionResponse{
			ResponseInfo: dto.ResponseInfo{
				APIID:    request.RequestInfo.APIID,
				Ver:      request.RequestInfo.Ver,
				Ts:       time.Now().UnixMilli(),
				ResMsgID: "uief87324",
				MsgID:    request.RequestInfo.MsgID,
				Status:   "successful",
			},
			SewerageConnections: []dto.SewerageConnection{
				request.SewerageConnection,
			},
		}

	response.WriteJSON(
		w,
		http.StatusOK,
		createResponse,
	)
}

func (h *SewerageHandler) SearchConnection(
	w http.ResponseWriter,
	r *http.Request,
) {

	tenantID :=
		r.URL.Query().Get("tenantId")

	applicationNumber :=
		r.URL.Query().Get("applicationNumber")

	if tenantID == "" {

		response.WriteError(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"tenantId is required",
		)

		return
	}

	if applicationNumber == "" {

		response.WriteError(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"applicationNumber is required",
		)

		return
	}

	var request dto.SearchSewerageConnectionRequest

	_ = json.NewDecoder(r.Body).Decode(&request)

	connections, err :=
		h.service.SearchConnection(
			tenantID,
			applicationNumber,
		)

	if err != nil {

		response.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			err.Error(),
		)

		return
	}

	searchResponse :=
		dto.SearchSewerageConnectionResponse{
			ResponseInfo: dto.ResponseInfo{
				APIID:    request.RequestInfo.APIID,
				Ver:      request.RequestInfo.Ver,
				Ts:       time.Now().UnixMilli(),
				ResMsgID: "uief87324",
				MsgID:    request.RequestInfo.MsgID,
				Status:   "successful",
			},
			SewerageConnections: connections,
			TotalCount:          len(connections),
		}

	response.WriteJSON(
		w,
		http.StatusOK,
		searchResponse,
	)
}
