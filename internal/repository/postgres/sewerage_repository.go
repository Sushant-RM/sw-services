package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/BrajK111/sw-services/internal/domain/dto"
)

type SewerageRepository interface {
	CreateConnection(
		connection dto.SewerageConnection,
		applicationNumber string,
		id string,
	) error

	SearchConnection(
		tenantID string,
		applicationNumber string,
	) ([]dto.SewerageConnection, error)
}

type sewerageRepository struct {
	db *sql.DB
}

func NewSewerageRepository(db *sql.DB) SewerageRepository {
	return &sewerageRepository{
		db: db,
	}
}

func (r *sewerageRepository) CreateConnection(
	connection dto.SewerageConnection,
	applicationNumber string,
	id string,
) error {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	query := `
INSERT INTO eg_sw_connection (
	id,
	tenant_id,
	application_number,
	property_id,
	connection_type,
	road_type,
	road_cutting_area,
	application_status,
	channel
)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
`

	_, err := r.db.ExecContext(
		ctx,
		query,
		id,
		connection.TenantID,
		applicationNumber,
		connection.PropertyID,
		connection.ConnectionType,
		connection.RoadType,
		connection.RoadCuttingArea,
		connection.ApplicationStatus,
		connection.Channel,
	)

	return err
}

func (r *sewerageRepository) SearchConnection(
	tenantID string,
	applicationNumber string,
) ([]dto.SewerageConnection, error) {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	query := `
SELECT
	tenant_id,
	property_id,
	connection_type,
	road_type,
	road_cutting_area,
	application_status,
	channel
FROM eg_sw_connection
WHERE tenant_id = $1
AND application_number = $2
`

	rows, err := r.db.QueryContext(
		ctx,
		query,
		tenantID,
		applicationNumber,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var connections []dto.SewerageConnection

	for rows.Next() {

		var connection dto.SewerageConnection

		err := rows.Scan(
			&connection.TenantID,
			&connection.PropertyID,
			&connection.ConnectionType,
			&connection.RoadType,
			&connection.RoadCuttingArea,
			&connection.ApplicationStatus,
			&connection.Channel,
		)
		if err != nil {
			return nil, err
		}

		connection.ConnectionHolders = []dto.ConnectionHolder{}
		connection.PlumberInfo = []dto.PlumberInfo{}
		connection.RoadCuttingInfo = []dto.RoadCuttingInfo{}
		connection.ProcessInstance = dto.ProcessInstance{
			Action: "INITIATE",
		}

		connections = append(connections, connection)
	}

	return connections, nil
}
