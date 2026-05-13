package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/BrajK111/sw-services/internal/domain/dto"
	"github.com/BrajK111/sw-services/internal/repository/mapper"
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

func NewSewerageRepository(
	db *sql.DB,
) SewerageRepository {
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

	connectionHoldersJSON, _ :=
		json.Marshal(connection.ConnectionHolders)

	plumberInfoJSON, _ :=
		json.Marshal(connection.PlumberInfo)

	roadCuttingInfoJSON, _ :=
		json.Marshal(connection.RoadCuttingInfo)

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
	channel,
	connection_holders,
	plumber_info,
	road_cutting_info,
	created_by,
	last_modified_by,
	created_time,
	last_modified_time
)
VALUES (
	$1,
	$2,
	$3,
	$4,
	$5,
	$6,
	$7,
	$8,
	$9,
	$10,
	$11,
	$12,
	$13,
	$14,
	$15,
	$16
)
`

	currentTime := time.Now().UnixMilli()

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
		connectionHoldersJSON,
		plumberInfoJSON,
		roadCuttingInfoJSON,
		"system",
		"system",
		currentTime,
		currentTime,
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
	application_number,
	connection_type,
	road_type,
	road_cutting_area,
	application_status,
	channel,
	connection_holders,
	plumber_info,
	road_cutting_info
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

		var connectionHoldersData []byte
		var plumberInfoData []byte
		var roadCuttingInfoData []byte

		err := rows.Scan(
			&connection.TenantID,
			&connection.PropertyID,
			&connection.ApplicationNumber,
			&connection.ConnectionType,
			&connection.RoadType,
			&connection.RoadCuttingArea,
			&connection.ApplicationStatus,
			&connection.Channel,
			&connectionHoldersData,
			&plumberInfoData,
			&roadCuttingInfoData,
		)
		if err != nil {
			return nil, err
		}

		connection.ConnectionHolders, err =
			mapper.ParseConnectionHolders(
				connectionHoldersData,
			)
		if err != nil {
			return nil, err
		}

		connection.PlumberInfo, err =
			mapper.ParsePlumberInfo(
				plumberInfoData,
			)
		if err != nil {
			return nil, err
		}

		connection.RoadCuttingInfo, err =
			mapper.ParseRoadCuttingInfo(
				roadCuttingInfoData,
			)
		if err != nil {
			return nil, err
		}

		connection.ProcessInstance =
			dto.ProcessInstance{
				Action: "INITIATE",
			}

		connections =
			append(connections, connection)
	}

	return connections, nil
}
