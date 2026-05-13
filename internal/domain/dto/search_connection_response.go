package dto

type SearchSewerageConnectionResponse struct {
	ResponseInfo        ResponseInfo         `json:"ResponseInfo"`
	SewerageConnections []SewerageConnection `json:"SewerageConnections"`
	TotalCount          int                  `json:"TotalCount"`
}
