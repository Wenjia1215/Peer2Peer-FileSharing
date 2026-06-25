package models

import "mime/multipart"

type AddRequest struct {
	ID           string                `json:"id,omitempty"`
	Owner        string                `json:"owner"`
	FileReceived *multipart.FileHeader `form:"File"`
}

type AddResponse struct {
	Hash  string `json:"Hash" bson:"Hash"`
	Name  string `json:"Name" bson:"Name"`
	Size  string `json:"Size" bson:"Size"`
	Link  string `json:"Link" bson:"Link"`
	Owner string `json:"Owner" bson:"Owner"`
}
