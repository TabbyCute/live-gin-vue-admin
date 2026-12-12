package model

type Request struct {
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Values   map[string]any `json:"values"`
}
