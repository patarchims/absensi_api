package handler

import (
	"absensi_api/modules/files/dto"
	"absensi_api/pkg/helper"
	"fmt"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type FileHandler struct {
	Logging *logrus.Logger
}

func (sh *FileHandler) UploadImageOdontogramFiberHandler(c *fiber.Ctx) error {
	files, errs := c.FormFile("files")

	if errs != nil {
		sh.Logging.Info(errs.Error())
		response := helper.APIResponseFailure("File tidak ditemukan", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	sh.Logging.Debug("Files image di terima")

	var fileName = c.FormValue("filename")

	if fileName == "" {
		response := helper.APIResponseFailure("File Name harus diisi", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	sh.Logging.Info("Files name di terima")

	tipe := strings.Split(files.Filename, ".")

	path := fmt.Sprintf("files/%s.%s", fileName, tipe[1])

	// UPLOAD FILE
	errs1 := c.SaveFile(files, path)

	if errs1 != nil {
		sh.Logging.Info(errs1.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// SIMPAN DATA
	data := dto.ResponseFiles{Files: path, FileName: fileName}
	sh.Logging.Info("File berhasil diupload")

	response := helper.APIResponse("Gambar berhasil diupload", http.StatusOK, data)
	sh.Logging.Info("Data berhasil disimpan")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (sh *FileHandler) UploadJurnalFiberHandler(c *fiber.Ctx) error {
	files, errs := c.FormFile("files")

	if errs != nil {
		sh.Logging.Info(errs.Error())
		response := helper.APIResponseFailure("File tidak ditemukan", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	sh.Logging.Debug("Files image di terima")

	var fileName = c.FormValue("filename")

	if fileName == "" {
		response := helper.APIResponseFailure("File Name harus diisi", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	sh.Logging.Info("Files name di terima")

	tipe := strings.Split(files.Filename, ".")

	path := fmt.Sprintf("files/jurnal/%s.%s", fileName, tipe[1])

	// UPLOAD FILE
	errs1 := c.SaveFile(files, path)

	if errs1 != nil {
		sh.Logging.Info(errs1.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// SIMPAN DATA
	data := dto.ResponseFiles{Files: path, FileName: fileName}
	sh.Logging.Info("File berhasil diupload")

	response := helper.APIResponse("Gambar berhasil diupload", http.StatusOK, data)
	sh.Logging.Info("Data berhasil disimpan")
	return c.Status(fiber.StatusOK).JSON(response)

}

func (sh *FileHandler) UploadJurnalTestFiberHandler(c *fiber.Ctx) error {
	files, errs := c.FormFile("files")

	if errs != nil {
		sh.Logging.Info(errs.Error())
		response := helper.APIResponseFailure("File tidak ditemukan", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	sh.Logging.Debug("Files image di terima")

	var fileName = c.FormValue("filename")

	if fileName == "" {
		response := helper.APIResponseFailure("File Name harus diisi", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	sh.Logging.Info("Files name di terima")

	tipe := strings.Split(files.Filename, ".")

	path := fmt.Sprintf("files/jurnal_test/%s.%s", fileName, tipe[1])

	// UPLOAD FILE
	errs1 := c.SaveFile(files, path)

	if errs1 != nil {
		sh.Logging.Info(errs1.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// SIMPAN DATA
	data := dto.ResponseFiles{Files: path, FileName: fileName}
	sh.Logging.Info("File berhasil diupload")

	response := helper.APIResponse("Gambar berhasil diupload", http.StatusOK, data)
	sh.Logging.Info("Data berhasil disimpan")
	return c.Status(fiber.StatusOK).JSON(response)

}

func (sh *FileHandler) UploadPhotoProfileFiberHandler(c *fiber.Ctx) error {
	files, errs := c.FormFile("files")

	if errs != nil {
		sh.Logging.Info(errs.Error())
		response := helper.APIResponseFailure("File tidak ditemukan", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	sh.Logging.Debug("Files image di terima")

	var fileName = c.FormValue("filename")

	if fileName == "" {
		response := helper.APIResponseFailure("File Name harus diisi", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	sh.Logging.Info("Files name di terima")

	tipe := strings.Split(files.Filename, ".")

	path := fmt.Sprintf("files/profil/%s.%s", fileName, tipe[1])

	// UPLOAD FILE
	errs1 := c.SaveFile(files, path)

	if errs1 != nil {
		sh.Logging.Info(errs1.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// SIMPAN DATA
	data := dto.ResponseFiles{Files: path, FileName: fileName}
	sh.Logging.Info("File berhasil diupload")

	response := helper.APIResponse("Gambar berhasil diupload", http.StatusOK, data)
	sh.Logging.Info("Data berhasil disimpan")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (sh *FileHandler) UploadPhotoLogoFiberHandler(c *fiber.Ctx) error {
	files, errs := c.FormFile("files")

	if errs != nil {
		sh.Logging.Info(errs.Error())
		response := helper.APIResponseFailure("File tidak ditemukan", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	sh.Logging.Debug("Files image di terima")

	var fileName = c.FormValue("filename")

	if fileName == "" {
		response := helper.APIResponseFailure("File Name harus diisi", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	sh.Logging.Info("Files name di terima")

	tipe := strings.Split(files.Filename, ".")

	path := fmt.Sprintf("files/logo/%s.%s", fileName, tipe[1])

	// UPLOAD FILE
	errs1 := c.SaveFile(files, path)

	if errs1 != nil {
		sh.Logging.Info(errs1.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// SIMPAN DATA
	data := dto.ResponseFiles{Files: path, FileName: fileName}
	sh.Logging.Info("File berhasil diupload")

	response := helper.APIResponse("Gambar berhasil diupload", http.StatusOK, data)
	sh.Logging.Info("Data berhasil disimpan")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (sh *FileHandler) UploadAssetsFiberHandler(c *fiber.Ctx) error {
	files, errs := c.FormFile("files")

	if errs != nil {
		sh.Logging.Info(errs.Error())
		response := helper.APIResponseFailure("File tidak ditemukan", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	var fileName = c.FormValue("filename")

	if fileName == "" {
		response := helper.APIResponseFailure("File Name harus diisi", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	sh.Logging.Info("Files name di terima")

	tipe := strings.Split(files.Filename, ".")

	path := fmt.Sprintf("files/assets/%s.%s", fileName, tipe[1])

	// UPLOAD FILE
	errs1 := c.SaveFile(files, path)

	if errs1 != nil {
		sh.Logging.Info(errs1.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// SIMPAN DATA
	data := dto.ResponseFiles{Files: path, FileName: fileName}

	response := helper.APIResponse("Gambar berhasil diupload", http.StatusOK, data)
	return c.Status(fiber.StatusOK).JSON(response)
}

const imagePassword = "secure123"

func (sh *FileHandler) OnGetFileJurnalHandler(c *fiber.Ctx) error {
	sh.Logging.Info("GET FILE JURNAL")
	// password := c.Query("password")
	// if password != imagePassword {
	// 	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
	// 		"error": "Invalid password",
	// 	})
	// }

	// filename := c.Params("filename")
	// sh.Logging.Info(filename)
	// imagePath := filename

	// // Cek apakah file ada

	// if _, err := os.Stat(imagePath); os.IsNotExist(err) {
	// 	sh.Logging.Info(imagePath)
	// 	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
	// 		"error": "Image not found",
	// 	})
	// }

	return c.SendFile("imagePath")

}
