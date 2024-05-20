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

	response := helper.APIResponse("OK", http.StatusOK, list)
	return c.Status(fiber.StatusOK).JSON(response)
}

func (a *ActHandler) OnGetAllKodeCabangFiberHandler(c *fiber.Ctx) error {
	list, errs := a.AcctRepository.GetAllKodeCabRepository()

	if errs != nil {
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if len(list) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// LAKUKAN MAPPING DATA

	mapper := a.MapperAcct.ToMapperKodeCabb(list)

	response := helper.APIResponse("OK", http.StatusOK, mapper)
	return c.Status(fiber.StatusOK).JSON(response)

}
