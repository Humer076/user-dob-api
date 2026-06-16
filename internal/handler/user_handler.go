package handler

import (
	"errors"
	"strconv"

	"anyx/internal/models"
	"anyx/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	service  *service.UserService
	validate *validator.Validate
	logger   *zap.Logger
}

func NewUserHandler(service *service.UserService, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: validator.New(),
		logger:   logger,
	}
}

// Create creates a new user.
// @Summary Create user
// @Description Create a user with name and date of birth.
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.UserRequest true "User data"
// @Success 201 {object} models.UserResponse
// @Failure 400 {object} models.ErrorResponse
// @Router /users [post]
func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req models.UserRequest
	if err := c.BodyParser(&req); err != nil {
		return errorJSON(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return errorJSON(c, fiber.StatusBadRequest, "name and dob are required; dob must be YYYY-MM-DD")
	}

	user, err := h.service.Create(c.Context(), req)
	if err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user created", zap.Int32("user_id", user.ID), zap.String("request_id", requestID(c)))
	return c.Status(fiber.StatusCreated).JSON(user)
}

// GetByID returns one user with calculated age.
// @Summary Get user by id
// @Description Get one user by id. Age is calculated dynamically.
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} models.UserWithAgeResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /users/{id} [get]
func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return errorJSON(c, fiber.StatusBadRequest, "invalid user id")
	}

	user, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user fetched", zap.Int32("user_id", id), zap.String("request_id", requestID(c)))
	return c.JSON(user)
}

// List returns all users with calculated age.
// @Summary List users
// @Description Get all users. Age is calculated dynamically.
// @Tags users
// @Produce json
// @Success 200 {array} models.UserWithAgeResponse
// @Router /users [get]
func (h *UserHandler) List(c *fiber.Ctx) error {
	users, err := h.service.List(c.Context())
	if err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("users listed", zap.Int("count", len(users)), zap.String("request_id", requestID(c)))
	return c.JSON(users)
}

// Update updates an existing user.
// @Summary Update user
// @Description Update user name and date of birth.
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param user body models.UserRequest true "Updated user data"
// @Success 200 {object} models.UserResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Router /users/{id} [put]
func (h *UserHandler) Update(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return errorJSON(c, fiber.StatusBadRequest, "invalid user id")
	}

	var req models.UserRequest
	if err := c.BodyParser(&req); err != nil {
		return errorJSON(c, fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.validate.Struct(req); err != nil {
		return errorJSON(c, fiber.StatusBadRequest, "name and dob are required; dob must be YYYY-MM-DD")
	}

	user, err := h.service.Update(c.Context(), id, req)
	if err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user updated", zap.Int32("user_id", id), zap.String("request_id", requestID(c)))
	return c.JSON(user)
}

// Delete removes a user.
// @Summary Delete user
// @Description Delete user by id.
// @Tags users
// @Param id path int true "User ID"
// @Success 204
// @Failure 404 {object} models.ErrorResponse
// @Router /users/{id} [delete]
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id, err := parseID(c)
	if err != nil {
		return errorJSON(c, fiber.StatusBadRequest, "invalid user id")
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}

	h.logger.Info("user deleted", zap.Int32("user_id", id), zap.String("request_id", requestID(c)))
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) handleError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return errorJSON(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrInvalidDOB), errors.Is(err, service.ErrFutureDOB):
		return errorJSON(c, fiber.StatusBadRequest, err.Error())
	default:
		h.logger.Error("request failed", zap.Error(err), zap.String("request_id", requestID(c)))
		return errorJSON(c, fiber.StatusInternalServerError, "internal server error")
	}
}

func parseID(c *fiber.Ctx) (int32, error) {
	id, err := strconv.ParseInt(c.Params("id"), 10, 32)
	if err != nil || id < 1 {
		return 0, errors.New("invalid id")
	}
	return int32(id), nil
}

func requestID(c *fiber.Ctx) string {
	id, _ := c.Locals("requestId").(string)
	return id
}

func errorJSON(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(models.ErrorResponse{Error: message})
}
