package model

// Request /user_fortune に送るリクエストBody
type Request struct {
	UserID int    `json:"user_id"`
	Name   string `json:"name"`
}

// Response /user_fortune から返るレスポンスBody
type Response struct {
	Status int    `json:"status"`
	Data   string `json:"data"`
}
