package models

// RegisterRequest is the request/record model for user registration.
type RegisterRequest struct {
	Username     string `json:"Username" bson:"Username"`
	UserPassword string `json:"UserPassword" bson:"UserPassword"`
	Number       string `json:"Number" bson:"Number"`
	Email        string `json:"Email" bson:"Email"`
	FirstName    string `json:"FirstName" bson:"Fname"`
	LastName     string `json:"LastName" bson:"Lname"`
	LastLogin    string `json:"LastLogin,omitempty" bson:"LastLogin,omitempty"`
	Token        string `json:"Token,omitempty" bson:"Token,omitempty"`
}

type RegisterResponse struct {
	Status string `json:"status"`
	Token  string `json:"Token,omitempty"`
}
