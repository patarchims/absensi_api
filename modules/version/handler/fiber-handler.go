package handler

import (
	"absensi_api/pkg/helper"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func (uh *VersionHandler) GetVersionFiberHandler(c *fiber.Ctx) error {

	value, err := uh.VersionRepo.VersionAppRespository()

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	response := helper.APIResponse("Ok", http.StatusOK, value)
	return c.Status(fiber.StatusOK).JSON(response)
}
