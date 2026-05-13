package service

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/BrajK111/sw-services/internal/domain/dto"
	"github.com/BrajK111/sw-services/internal/repository/postgres"
)

type SewerageService interface {
	CreateConnection(req dto.CreateConnectionRequest) (dto.CreateConnectionResponse, error)
	SearchConnection(tenantID string, applicationNumber string) (dto.SearchConnectionResponse, error)
}

type sewerageService struct {
	repository postgres.SewerageRepository
}

func NewSewerageService(
	repository postgres.SewerageRepository,
) SewerageService {
	return &sewerageService{
		repository: repository,
	}
}

func (s *sewerageService) CreateConnection(
	req dto.CreateConnectionRequest,
) (dto.CreateConnectionResponse, error) {

	connection := req.SewerageConnection

	if connection.ConnectionHolders == nil {
		connection.ConnectionHolders = []dto.ConnectionHolder{}
	}

	if connection.PlumberInfo == nil {
		connection.PlumberInfo = []dto.PlumberInfo{}
	}

	if connection.RoadCuttingInfo == nil {
		connection.RoadCuttingInfo = []dto.RoadCuttingInfo{}
	}

	if connection.ProcessInstance.Action == "" {
		connection.ProcessInstance.Action = "INITIATE"
	}

	id := uuid.New().String()

	applicationNumber := fmt.Sprintf(
		"SW-APP-%s",
		uuid.New().String()[:8],
	)

	err := s.repository.CreateConnection(
		connection,
		applicationNumber,
		id,
	)
	if err != nil {
		return dto.CreateConnectionResponse{}, err
	}

	response := dto.CreateConnectionResponse{
		Message:           "Sewerage connection created successfully",
		ApplicationNumber: applicationNumber,
		Data:              connection,
	}

	return response, nil
}

func (s *sewerageService) SearchConnection(
	tenantID string,
	applicationNumber string,
) (dto.SearchConnectionResponse, error) {

	connections, err := s.repository.SearchConnection(
		tenantID,
		applicationNumber,
	)
	if err != nil {
		return dto.SearchConnectionResponse{}, err
	}

	response := dto.SearchConnectionResponse{
		TotalCount:          len(connections),
		SewerageConnections: connections,
	}

	return response, nil
}
