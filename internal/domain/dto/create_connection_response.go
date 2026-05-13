package dto

type ResponseInfo struct {
	APIID    string `json:"apiId"`
	Ver      string `json:"ver"`
	Ts       int64  `json:"ts"`
	ResMsgID string `json:"resMsgId"`
	MsgID    string `json:"msgId"`
	Status   string `json:"status"`
}

type CreateSewerageConnectionResponse struct {
	ResponseInfo        ResponseInfo         `json:"ResponseInfo"`
	SewerageConnections []SewerageConnection `json:"SewerageConnections"`
}
