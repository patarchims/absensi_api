package handler

import (
	"absensi_api/pkg/helper"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func (a *ActHandler) GetLokasiCabangFiberHandler(c *fiber.Ctx) error {

	list, err := a.AcctRepository.GetAllCabangRepository()

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if len(list) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	return c.Status(fiber.StatusOK).JSON(response)

}
