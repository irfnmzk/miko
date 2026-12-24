package api

type ItemPage struct {
	Items   []Item `json:"items"`
	HasMore bool   `json:"hasMore"`
}
