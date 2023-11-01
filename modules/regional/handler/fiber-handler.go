package handler

import (
	"absensi_api/pkg/helper"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

func (dh *RegionalHandler) GetAllProvinsiFiberHandler(c *fiber.Ctx) error {

	list, err := dh.RegionalRepo.GetAllProvinsiRepository()
	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if len(list) == 0 {
		msg := "Data provinsi kosong"
		dh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (dh *RegionalHandler) GetProvAndKabFiberHandler(c *fiber.Ctx) error {
	namaProv := c.Params("namaProv")
	list, errs := dh.RegionalRepo.GetProvAndKabRepository(namaProv)

	if errs != nil {
		dh.Logging.Error(errs.Error())
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if len(list) == 0 {
		dh.Logging.Info("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	response := helper.APIResponse("OK", http.StatusOK, list)
	dh.Logging.Info(response)
	return c.Status(fiber.StatusOK).JSON(response)
}

func (dh *RegionalHandler) GetKabAndKecFiberHandler(c *fiber.Ctx) error {
	namaKab := c.Params("namaKab")
	list, err := dh.RegionalRepo.GetKabAndKecRepository(namaKab)
	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if len(list) == 0 {
		dh.Logging.Info("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	return c.Status(fiber.StatusAccepted).JSON(response)
}

func (dh *RegionalHandler) GetKelurahanByKecFiberHandler(c *fiber.Ctx) error {
	namaKec := c.Params("namaKec")
	list, err := dh.RegionalRepo.GetKelurahanByKecRepository(namaKec)
	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)

	}

	if len(list) == 0 {
		dh.Logging.Info("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	return c.Status(fiber.StatusOK).JSON(response)
}
