package models

type Account struct {
	AccountId   string
	Fullname    string
	Username    string
	PhoneNumber string
	Gmail       string
	Password    string
}

type SignUp struct {
	Username string`json:"username"`
	Gmail    string`json:"gmail"`
	Password string`json:"password"`
}

type CheckUser struct {
	Username string `json:"username"`
	Gmail    string `json:"gmail"`
}

type CheckOtp struct {
	Otp   string
	Gmail string
}

type CheckExistsResp struct{
	Exists bool
	Status string
}

type LoginReq struct {
	Gmail    string `json:"gmail"`
	Password string `json:"password"`
}