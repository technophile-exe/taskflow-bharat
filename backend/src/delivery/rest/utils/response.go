package utils

import "github.com/gofiber/fiber/v2"

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorBody  `json:"error,omitempty"`
}

type ErrorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func SendSuccess(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(Response{
		Success: true,
		Data:    data,
	})
}

func SendError(c *fiber.Ctx, status int, code, msg string, fields ...map[string]string) error {
	var f map[string]string
	if len(fields) > 0 {
		f = fields[0]
	}
	return c.Status(status).JSON(Response{
		Success: false,
		Error: &ErrorBody{
			Code:    code,
			Message: msg,
			Fields:  f,
		},
	})
}

func SendCreated(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(Response{
		Success: true,
		Data:    data,
	})
}
