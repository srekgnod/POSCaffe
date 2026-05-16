package handler

import (
	"cafe-pos/dto"
	"cafe-pos/models"
	"cafe-pos/repository"
	"cafe-pos/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserHandler struct {
	userRepo repository.UserRepository
	db       *gorm.DB
}

func NewUserHandler(userRepo repository.UserRepository, db *gorm.DB) *UserHandler {
	return &UserHandler{userRepo: userRepo, db: db}
}

func (h *UserHandler) GetUsers(c *fiber.Ctx) error {
	var pq dto.PaginationQuery
	if err := c.QueryParser(&pq); err != nil {
		return utils.ValidationError(c, "Invalid query")
	}
	pq.SetDefaults()

	users, total, err := h.userRepo.FindAll(pq.Offset(), pq.PerPage, pq.Search)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}

	var resp []dto.UserResponse
	for _, u := range users {
		resp = append(resp, dto.UserResponse{
			ID: u.ID.String(), Name: u.Name, Email: u.Email,
			Phone: u.Phone, Avatar: u.Avatar, RoleID: u.RoleID.String(),
			RoleName: u.Role.Name, IsActive: u.IsActive,
		})
	}

	totalPage := int(total) / pq.PerPage
	if int(total)%pq.PerPage > 0 {
		totalPage++
	}
	return utils.PaginatedResponse(c, "Users retrieved", resp, &dto.Meta{
		Page: pq.Page, PerPage: pq.PerPage, Total: total, TotalPage: totalPage,
	})
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "Invalid user ID")
	}
	user, err := h.userRepo.FindByID(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "User not found")
	}
	resp := dto.UserResponse{
		ID: user.ID.String(), Name: user.Name, Email: user.Email,
		Phone: user.Phone, Avatar: user.Avatar, RoleID: user.RoleID.String(),
		RoleName: user.Role.Name, IsActive: user.IsActive,
	}
	return utils.SuccessResponse(c, "User retrieved", resp)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return utils.ValidationError(c, "Invalid user ID")
	}
	user, err := h.userRepo.FindByID(id)
	if err != nil {
		return utils.ErrorResponse(c, fiber.StatusNotFound, "User not found")
	}

	var req dto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.ValidationError(c, "Invalid request body")
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.RoleID != "" {
		roleID, err := uuid.Parse(req.RoleID)
		if err == nil {
			user.RoleID = roleID
		}
	}
	if req.Password != "" {
		hashed, err := utils.HashPassword(req.Password)
		if err == nil {
			user.Password = hashed
		}
	}
	user.IsActive = req.IsActive

	if err := h.userRepo.Update(user); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "User updated", nil)
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, _ := uuid.Parse(c.Params("id"))
	if err := h.userRepo.Delete(id); err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "User deleted", nil)
}

func (h *UserHandler) GetRoles(c *fiber.Ctx) error {
	var roles []models.Role
	if err := h.db.Preload("Permissions").Find(&roles).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Roles retrieved", roles)
}

func (h *UserHandler) GetPermissions(c *fiber.Ctx) error {
	var perms []models.Permission
	if err := h.db.Order("module ASC, name ASC").Find(&perms).Error; err != nil {
		return utils.ErrorResponse(c, fiber.StatusInternalServerError, err.Error())
	}
	return utils.SuccessResponse(c, "Permissions retrieved", perms)
}
