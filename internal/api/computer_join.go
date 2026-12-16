package api

type JoinComputerRequest struct {
	Token    string `json:"token"`
	HostKey  string `json:"hostKey"`
	Image    string `json:"image"`
	Protocol int    `json:"protocol"`
}

type JoinComputerResponse struct {
	ComputerID string `json:"computerId"`
	Token      string `json:"token"`
	ServerKey  string `json:"serverKey"`
}
