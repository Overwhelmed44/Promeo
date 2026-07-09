package handlers

type RegisterModel struct {
	Addr   *string           `json:"addr,omitempty"`
	Labels map[string]string `json:"labels"`
}
