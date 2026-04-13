package auth

import (
	"github.com/gofiber/fiber/v2"
	"github.com/taskflow/backend/src/internal/domain"
	domain_auth "github.com/taskflow/backend/src/internal/domain/auth"
	common_utils "github.com/taskflow/backend/src/packages/common_utils"
	rest_utils "github.com/taskflow/backend/src/delivery/rest/utils"
)

type Controller struct {
	authUsecase domain_auth.Usecase
}

func NewAuthController(authUsecase domain_auth.Usecase) *Controller {
	return &Controller{authUsecase: authUsecase}
}

func (ac *Controller) Register(c *fiber.Ctx) error {
	var req domain_auth.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return domain.InvalidParamsError("invalid request body", nil)
	}
	if fields, err := common_utils.ValidateStruct(req); err != nil {
		return domain.InvalidParamsError("validation failed", fields)
	}

	result, err := ac.authUsecase.Register(c.UserContext(), req)
	if err != nil {
		return err
	}
	return rest_utils.SendCreated(c, result)
}

func (ac *Controller) Login(c *fiber.Ctx) error {
	var req domain_auth.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return domain.InvalidParamsError("invalid request body", nil)
	}
	if fields, err := common_utils.ValidateStruct(req); err != nil {
		return domain.InvalidParamsError("validation failed", fields)
	}

	result, err := ac.authUsecase.Login(c.UserContext(), req)
	if err != nil {
		return err
	}
	return rest_utils.SendSuccess(c, result)
}
