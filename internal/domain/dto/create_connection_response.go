package dto

type CreateConnectionResponse struct {
	Message           string             `json:"message"`
	ApplicationNumber string             `json:"applicationNumber"`
	Data              SewerageConnection `json:"data"`
}
