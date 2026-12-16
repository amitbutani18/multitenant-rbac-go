package dto

type WriteRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=80"`
	Description string `json:"description" validate:"max=300"`
}

type AssignRequest struct {
	RoleIDs []string `json:"role_ids" validate:"required,min=1,dive,uuid"`
}
