package service

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/BrajK111/sw-services/internal/domain/dto"
	"github.com/BrajK111/sw-services/internal/repository/postgres"
)

type SewerageService interface {
	CreateConnection(
		connection dto.SewerageConnection,
	) (string, error)

	SearchConnection(
		tenantID string,
		applicationNumber string,
	) ([]dto.SewerageConnection, error)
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
	connection dto.SewerageConnection,
) (string, error) {

	id := uuid.New().String()

	applicationNumber :=
		fmt.Sprintf(
			"SW-APP-%s",
			id[:8],
		)

	connection.ApplicationNumber =
		applicationNumber

	err := s.repository.CreateConnection(
		connection,
		applicationNumber,
		id,
	)
	if err != nil {
		return "", err
	}

	return applicationNumber, nil
}

func (s *sewerageService) SearchConnection(
	tenantID string,
	applicationNumber string,
) ([]dto.SewerageConnection, error) {

	connections, err :=
		s.repository.SearchConnection(
			tenantID,
			applicationNumber,
		)
	if err != nil {
		return nil, err
	}

	return connections, nil
}
