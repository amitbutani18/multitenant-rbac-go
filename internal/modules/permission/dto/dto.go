package dto

type GrantRequest struct {
	PermissionIDs []string `json:"permission_ids" validate:"required,min=1,dive,uuid"`
}
