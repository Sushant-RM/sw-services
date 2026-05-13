package dto

type SearchConnectionResponse struct {
	TotalCount          int                  `json:"TotalCount"`
	SewerageConnections []SewerageConnection `json:"SewerageConnections"`
}
