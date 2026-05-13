package validator

import (
	"errors"

	"github.com/BrajK111/sw-services/internal/domain/dto"
)

func ValidateSearchRequest(
	tenantID string,
) error {

	if tenantID == "" {
		return errors.New("tenantId is required")
	}

	return nil
}

func ValidateCreateRequest(
	request dto.CreateConnectionRequest,
) error {

	if request.SewerageConnection.TenantID == "" {
		return errors.New("tenantId is required")
	}

	return nil
}
