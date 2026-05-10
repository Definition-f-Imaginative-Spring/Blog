package mapper

import (
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
)

// PermissionsToResponse 将权限实体列表转换为 DTO 列表
func PermissionsToResponse(perms []entity.Permission) []dto.PermissionResponse {
	if perms == nil {
		return nil
	}

	permsDTO := make([]dto.PermissionResponse, 0, len(perms))
	for _, p := range perms {
		permsDTO = append(permsDTO, dto.PermissionResponse{
			ID:         p.ID,
			Name:       p.Name,
			Category:   p.Category,
			Slug:       p.Slug,
			Type:       p.Type,
			Status:     p.Status,
			HttpMethod: p.HttpMethod,
			HttpPath:   p.HttpPath,
			Sort:       p.Sort,
		})
	}
	return permsDTO
}
