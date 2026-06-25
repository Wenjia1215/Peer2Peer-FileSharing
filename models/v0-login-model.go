package models

type LoginRequest struct {
	Username     string `json:"Username"`
	UserPassword string `json:"UserPassword"`
}

type LoginResponse struct {
	Token string `json:"Token"`
}
