package api

type ItemPage struct {
	Items    []Item `json:"items"`
	HasOlder bool   `json:"hasOlder"`
	HasNewer bool   `json:"hasNewer"`
}
