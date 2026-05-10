package request

import "Blog/pkg/response"

type RoleListRequest struct {
	response.PageRequest
	Name   string `form:"name" json:"name"`
	Slug   string `form:"slug" json:"slug"`
	Status *int   `form:"status" json:"status" binding:"omitempty,oneof=0 1"`
}

type CreateRoleRequest struct {
	Name   string `json:"name" binding:"required,max=50"`
	Slug   string `json:"slug" binding:"required,max=50"`
	Status int    `json:"status" binding:"oneof=0 1"`
}

type UpdateRoleRequest struct {
	Name   *string `json:"name" binding:"omitempty,max=50"`
	Slug   *string `json:"slug" binding:"omitempty,max=50"`
	Status *int    `json:"status" binding:"omitempty,oneof=0 1"`
}

type UpdateRolePermissionRequest struct {
	MenuIDs       *[]int `json:"menu_ids"`
	PermissionIDs *[]int `json:"permission_ids"`
}
