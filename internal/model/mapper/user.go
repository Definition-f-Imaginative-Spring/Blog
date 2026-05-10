package mapper

import (
	dto "Blog/internal/model/dto/response"
	"Blog/internal/model/entity"
)

func UserToResponse(user *entity.User) *dto.UserResponse {
	if user == nil {
		return nil
	}

	roleSlugs := make([]string, 0, len(user.Roles))
	for _, r := range user.Roles {
		if r.Slug != "" {
			roleSlugs = append(roleSlugs, r.Slug)
			continue
		}
		roleSlugs = append(roleSlugs, r.Name)
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Avatar:    user.Avatar,
		Status:    user.Status,
		Roles:     roleSlugs,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
