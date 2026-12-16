package dto

type AdminRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type CreateRequest struct {
	Name  string        `json:"name" validate:"required,min=2,max=120"`
	Code  string        `json:"code" validate:"required,min=2,max=40"`
	Admin *AdminRequest `json:"admin" validate:"omitempty"`
}

type UpdateRequest struct {
	Name string `json:"name" validate:"required,min=2,max=120"`
	Code string `json:"code" validate:"required,min=2,max=40"`
}

type StatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active suspended"`
}

type MemberRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}
