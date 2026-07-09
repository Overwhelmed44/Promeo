package handlers

type RegisterModel struct {
	Addr *struct {
		Host  *string `json:"host,omitempty"`
		Ports []uint  `json:"ports"`
	} `json:"addr,omitempty"`
	Labels map[string]string `json:"labels"`
}
