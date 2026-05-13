package dto

type Role struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	TenantID string `json:"tenantId"`
}

type UserInfo struct {
	ID           int    `json:"id"`
	UUID         string `json:"uuid"`
	UserName     string `json:"userName"`
	Name         string `json:"name"`
	MobileNumber string `json:"mobileNumber"`
	TenantID     string `json:"tenantId"`
	Type         string `json:"type"`
	Roles        []Role `json:"roles"`
}

type RequestInfo struct {
	APIID     string   `json:"apiId"`
	Ver       string   `json:"ver"`
	Ts        int64    `json:"ts"`
	Action    string   `json:"action"`
	MsgID     string   `json:"msgId"`
	AuthToken string   `json:"authToken"`
	UserInfo  UserInfo `json:"userInfo"`
}

type ProcessInstance struct {
	Action string `json:"action"`
}

type ConnectionHolder struct {
	Name                string `json:"name"`
	Gender              string `json:"gender"`
	MobileNumber        string `json:"mobileNumber"`
	FatherOrHusbandName string `json:"fatherOrHusbandName"`
	Relationship        string `json:"relationship"`
	OwnerType           string `json:"ownerType"`
	TenantID            string `json:"tenantId"`
}

type PlumberInfo struct {
	Name         string `json:"name"`
	LicenseNo    string `json:"licenseNo"`
	MobileNumber string `json:"mobileNumber"`
}

type RoadCuttingInfo struct {
	RoadType        string `json:"roadType"`
	RoadCuttingArea int    `json:"roadCuttingArea"`
}

type SewerageConnection struct {
	ID                string             `json:"id,omitempty"`
	TenantID          string             `json:"tenantId"`
	PropertyID        string             `json:"propertyId"`
	ApplicationNumber string             `json:"applicationNumber,omitempty"`
	ConnectionType    string             `json:"connectionType"`
	RoadType          string             `json:"roadType"`
	RoadCuttingArea   int                `json:"roadCuttingArea"`
	ApplicationStatus string             `json:"applicationStatus"`
	Channel           string             `json:"channel"`
	ConnectionHolders []ConnectionHolder `json:"connectionHolders"`
	PlumberInfo       []PlumberInfo      `json:"plumberInfo"`
	RoadCuttingInfo   []RoadCuttingInfo  `json:"roadCuttingInfo"`
	ProcessInstance   ProcessInstance    `json:"processInstance"`
}

type CreateSewerageConnectionRequest struct {
	RequestInfo        RequestInfo        `json:"RequestInfo"`
	SewerageConnection SewerageConnection `json:"SewerageConnection"`
}

type SearchSewerageConnectionRequest struct {
	RequestInfo RequestInfo `json:"RequestInfo"`
}
