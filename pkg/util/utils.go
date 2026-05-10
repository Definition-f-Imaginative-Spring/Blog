package util

import (
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
	"Blog/internal/repository"
)

// AggregateUserPermissionsAndMenus 生成树
func AggregateUserPermissionsAndMenus(roleRepo repository.RoleRepository, user *entity.User) ([]dto.PermissionResponse, []entity.Menu) {
	permMap := make(map[int]entity.Permission)
	menuMap := make(map[int]entity.Menu)
	for _, r := range user.Roles {
		if r.Status != 1 {
			continue
		}
		role, err := roleRepo.FindBySlug(r.Slug)
		if err != nil || role == nil {
			continue
		}
		for _, p := range role.Permissions {
			if p.Status == 1 {
				permMap[p.ID] = p
			}
		}
		for _, m := range role.Menus {
			if m.Status == 1 {

				menuMap[m.ID] = m
			}
		}
	}
	permsDTO := make([]dto.PermissionResponse, 0, len(permMap))
	for _, p := range permMap {
		permsDTO = append(permsDTO, dto.PermissionResponse{
			ID:         p.ID,
			Name:       p.Name,
			Category:   p.Category,
			Slug:       p.Slug,
			Type:       p.Type,
			Status:     p.Status,
			HttpMethod: p.HttpMethod,
			HttpPath:   p.HttpPath,
		})
	}
	menus := make([]entity.Menu, 0, len(menuMap))
	for _, m := range menuMap {
		menus = append(menus, m)
	}
	return permsDTO, menus
}

// BuildRoles 聚合角色
func BuildRoles(user *entity.User) []string {
	roles := make([]string, 0, len(user.Roles))
	for _, r := range user.Roles {
		if r.Status == 1 {
			roles = append(roles, r.Slug)
		}
	}
	return roles
}
