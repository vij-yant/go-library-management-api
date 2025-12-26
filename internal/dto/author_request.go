package dto


type CreateAuthorRequest struct {
	FullName string `json:"full_name"`
	Country string 	`json:"country"`
}