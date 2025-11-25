package models

type NumberAddRequest struct {
	Value int `json:"value"`
}

type NumberAddResponse struct {
	Numbers []int `json:"numbers"`
}
