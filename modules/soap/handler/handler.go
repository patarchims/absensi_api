package handler

import (
	"absensi_api/helper"
	"absensi_api/modules/soap/dto"
	"absensi_api/modules/soap/entity"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

type SoapHandler struct {
	SoapUseCase    entity.SoapUseCase
	SoapRepository entity.SoapRepository
	SoapMapper     entity.SoapMapper
}

// @Summary			Simpan Assement Rawat Jalan Perawat
// @Description		Untuk menyimpan assement rawat jalan perawat
// @Tags			Soap
// @Produce			json
// @Accept			*/*
// @Param			x-token						path			string											true	"x-token"
// @Param			kebutuhan-edukasi			body			dto.RequestSaveAssementRawatJalanPerawat		true	"RequestSaveAssementRawatJalanPerawat"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{object}	dto.ResponseAssesRawatJalanPerawat
// @Router			/save-asses-rawatJalan-perawat	 	[post]
func (sh *SoapHandler) SaveAssesmentRawatJalanPerawat(c *gin.Context) {
	payload := new(dto.RequestSaveAssementRawatJalanPerawat)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	// INSERT ASSEMENT
	// RAWAT JALAN PERAWAT
	_, errs := sh.SoapUseCase.SaveAssementRawatJalanPerawat(c, *payload)
	if errs != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	get, _ := sh.SoapRepository.GetAssementRawatJalanPerawat(c, payload.NoReg)

	mapper := sh.SoapMapper.ToAssesRawatJalanPerawat(get)

	response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "OK", mapper)
	log.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Save Asses Kebutuhan Edukasi
// @Description	Untuk melakukan simpan kebutuhan edukasi
// @Tags		Soap
// @Produce		json
// @Accept			*/*
// @Param			x-token		path		string		true	"x-token"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200		{object}	dto.ReqKebEdukasi
// @Router			/save-kebutuhanEdukasi/ [post]
func (sh *SoapHandler) SaveAssesKebEdukasi(c *gin.Context) {
	payload := new(dto.ReqKebEdukasi)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	// UPDATE ASSESMENT KEBUTUHAN EDUKASI
	_, errs := sh.SoapRepository.SaveAssesKebEdukasi(c, *payload)

	if errs != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse(errs.Error(), http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Data Berhasil Disimpan", http.StatusOK, "OK", payload)
	log.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary			Get Asses Kebutuhan Edukasi
// @Description		Untuk mendapatkan kebutuhan edukasi
// @Tags			Soap
// @Produce			json
// @Accept			*/*
// @Param			x-token				path			string					true	"x-token"
// @Param			kebutuhan-edukasi	body			dto.RequestGetData		true	"RequestGetData"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{object}	[]soap.Odontograms
// @Router			/get-kebutuhanEdukasi 	 	[get]
func (sh *SoapHandler) GetAssesKebEdukasi(c *gin.Context) {
	payload := new(dto.RequestGetData)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	edu, err := sh.SoapUseCase.GetKebutuhanEdukasi(c, payload.NoReg)
	if err != nil {
		log.Error(err.Error())
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", "")
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("OK", http.StatusOK, "OK", edu)
	log.Info("OK")
	c.JSON(http.StatusOK, response)

}

func (sh *SoapHandler) GetOdontogram(c *gin.Context) {
	payload := new(dto.RequestGetData)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	data, err := sh.SoapRepository.GetRecordOdontogram(c, payload.NoReg)
	m := map[string]any{}
	if err != nil {
		log.Error(err.Error())
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", "")
		c.JSON(http.StatusAccepted, response)
		return
	}

	values := reflect.ValueOf(data)
	typesOf := values.Type()

	// USING MAPPER TO UPDATE LIST OF ODONTOGRAM
	mapper := sh.SoapMapper.ToOdontogramModel(values, typesOf)
	for i := 0; i < values.NumField(); i++ {
		fmt.Printf("Field: %s\tValue: %v\n", typesOf.Field(i).Name, values.Field(i).Interface())
	}

	if mapper != nil {
		m["list"] = mapper
		response := helper.APIResponse("OK", http.StatusOK, "OK", m)
		log.Info("OK")
		c.JSON(http.StatusOK, response)
	} else {
		log.Error(err.Error())
		response := helper.APIResponseFailure("Data kosong", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

}

// @Summary			Get Skrining
// @Description		Untuk mendapatkanm data skrining
// @Tags			Soap
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			get-skrining					body			dto.RequestGetSkrining		true			"RequestGetSkrining"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/get-skrining		 		[post]
func (sh *SoapHandler) GetSkrining(c *gin.Context) {
	payload := new(dto.RequestGetSkrining)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	get, errs := sh.SoapRepository.GetSkrining(c, payload.NoReg)

	if errs != nil || get.Noreg == "" || len(get.Noreg) == 0 {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data tidak ditemukan", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	data := sh.SoapMapper.ToSkrining(get)

	response := helper.APIResponse("OK", http.StatusOK, "OK", data)
	log.Info("OK")
	c.JSON(http.StatusOK, response)

}

// @Summary			Simpan Assesment Rawat Jalan Dokter
// @Description		Untuk menyimpan assesment rawat jalan dokter
// @Tags			Soap
// @Produce			json
// @Accept			*/*
// @Param			x-token						path			string										true	"x-token"
// @Param			saveRawatjalan-dokter			body			dto.RequestSaveAssementRawatJalanDokter		true	"RequestSaveAssementRawatJalanDokter"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/saveRawatjalan-dokter	 	[post]
func (sh *SoapHandler) SaveAssmentRawatJalanDokter(c *gin.Context) {
	payload := new(dto.RequestSaveAssementRawatJalanDokter)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	_, err = sh.SoapUseCase.SaveAssesRawatJalanDokter(c, userID, *payload)

	if err != nil {
		log.Error(err.Error())
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", err.Error())
		c.JSON(http.StatusCreated, response)
		return
	}

	data, _ := sh.SoapUseCase.GetAssessRawatJalan(c, payload.NoReg)

	response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "Ok", data)
	log.Info("OK")
	c.JSON(http.StatusOK, response)

}

func (sh *SoapHandler) DetailRME(c *gin.Context) {
	payload := new(dto.RequestGetData)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

}

// @Summary			Insert Odontogram
// @Description		Untuk menyimpan data odontogram
// @Tags			Odontogram
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			insert-odontogram				body			dto.InsertOdontogram		true	"InsertOdontogram"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/insert-odontogram	 	[post]
func (sh *SoapHandler) InsertOdontogram(c *gin.Context) {
	payload := new(dto.InsertOdontogram)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	insert, err := sh.SoapRepository.InsertOndontogram(c, *payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data tidak ditemukan", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "Ok", insert)
	log.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary			List Odontogram
// @Description		Untuk mendapatkan data rme list odontogram
// @Tags			Odontogram
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			saveRawatjalan-dokter			body			dto.RequestGetData		true	"RequestGetData"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/list-odontogram	 	[post]
func (sh *SoapHandler) ListOdontogram(c *gin.Context) {
	payload := new(dto.RequestGetData)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	// GET ODONTOGRAM
	m := map[string]any{}
	odon, err := sh.SoapRepository.GetOdontogram(c, payload.NoReg)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data tidak ditemukan", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	if len(odon) == 0 {
		log.Info("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m["list"] = odon
	response := helper.APIResponse("Ok", http.StatusOK, "Ok", m)
	log.Info("OK")
	c.JSON(http.StatusOK, response)

}

// @Summary			Get Rawat jalan Perawat
// @Description		Untuk mendapatkan data rawat jalan perawat
// @Tags			Soap
// @Produce			json
// @Accept			*/*
// @Param			x-token						path		string		true	"x-token"
// @Param			rawat-jalan-perawwat		body		dto.RequestGetData		true	"RequestGetData"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200		{object}				 dto.ResponseAssesRawatJalanPerawat
// @Router			/get-asses-rawatJalan-perawat 	 [get]
func (sh *SoapHandler) GetRawatJalanPerawat(c *gin.Context) {
	payload := new(dto.RequestGetData)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	get, errs := sh.SoapRepository.GetAssementRawatJalanPerawat(c, payload.NoReg)

	if errs != nil || get.Noreg == "" {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data tidak ditemukan", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	log.Info(get)

	mapper := sh.SoapMapper.ToAssesRawatJalanPerawat(get)

	response := helper.APIResponse("OK", http.StatusOK, "OK", mapper)
	log.Info("OK")
	c.JSON(http.StatusOK, response)

}

// @Summary			Get Assesment Rawat Jalan Dokter
// @Description		Untuk mendapatkan data assement rawat jalan dokter
// @Tags			Soap
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			saveRawatjalan-dokter			body			dto.RequestGetData		true	"RequestGetData"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/saveRawatjalan-dokter	 	[post]
func (sh *SoapHandler) GetAssesRawatJalanDokter(c *gin.Context) {
	payload := new(dto.RequestGetData)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	data, err := sh.SoapUseCase.GetAssessRawatJalan(c, payload.NoReg)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("OK", http.StatusOK, "OK", data)
	log.Info("Data berhasil disimpan")
	c.JSON(http.StatusOK, response)

}

// @Summary			Delete Odontogram
// @Description		Untuk menghapus data odontogram
// @Tags			Odontogram
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			delete-odontogram			body			dto.RequestDeleteOdontogram		true	"RequestDeleteOdontogram"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/delete-odontogram	 		[post]
func (sh *SoapHandler) DeleteOdontogram(c *gin.Context) {
	payload := new(dto.RequestDeleteOdontogram)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	errs := sh.SoapUseCase.DeleteOdontogram(c, *payload)

	if errs != nil {
		log.Info(err.Error())
		response := helper.APIResponseFailure("Data gagal disimpan", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Data berhasil dihapus", http.StatusOK, "OK", payload)
	log.Info("Data berhasil disimpan")
	c.JSON(http.StatusOK, response)
}

func (sh *SoapHandler) InsertDiagnosa(c *gin.Context) {

	payload := new(dto.InsertDiagnosa)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

}

func (sh *SoapHandler) SaveAssesRawatJalanDokter(c *gin.Context) {
	payload := new(dto.RequestSaveAssementRawatJalanDokter)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	// SIMPAN RAWAT JALAN DOKTER
	value, err := sh.SoapUseCase.SaveAssesRawatJalanDokter(c, userID, *payload)
	if err != nil {
		log.Error(err.Error())
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", err.Error())
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "OK", value)
	log.Info("Data berhasil disimpan")
	c.JSON(http.StatusOK, response)
}

// @Summary			Simpan Odontogram
// @Description		Untuk menyimpan data odontogram
// @Tags			Odontogram
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			save-odontogram					body			dto.RequestSaveOdontogram		true		"RequestSaveOdontogram"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/save-odontogram	 		[post]
func (sh *SoapHandler) SaveSingleOdontogram(c *gin.Context) {
	payload := new(dto.RequestSaveOdontogram)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	errs := sh.SoapUseCase.InsertOdontogram(c, *payload)

	if errs != nil {
		log.Info(err.Error())
		response := helper.APIResponseFailure("Data gagal disimpan", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "OK", payload)
	log.Info("Data berhasil disimpan")
	c.JSON(http.StatusOK, response)
}

// @Summary			Simpan Skrining
// @Description		Untuk menyimpan data skrining
// @Tags			Soap
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			save-odontogram					body			dto.RequestSaveSkrining		true			"RequestSaveSkrining"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/save-skrining		 		[post]
func (sh *SoapHandler) SaveSkrining(c *gin.Context) {
	payload := new(dto.RequestSaveSkrining)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	detail, err := sh.SoapRepository.DetailSkrining(c, payload.NoReg)

	if err != nil || detail.Noreg == "" {
		// SIMPAN DATA BARU
		save, errs := sh.SoapRepository.SaveSkrining(c, *payload)
		if errs != nil {
			log.Info(err.Error())
			response := helper.APIResponseFailure("Data gagal disimpan", http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		data := sh.SoapMapper.ToSkrining(save)
		response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "OK", data)
		log.Info("Data berhasil disimpan")
		c.JSON(http.StatusOK, response)
	}

	if len(detail.Noreg) > 1 {
		// UPDATE DATA
		_, err := sh.SoapRepository.UpdateSkrining(c, *payload)
		if err != nil {
			log.Info(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		get, _ := sh.SoapRepository.GetSkrining(c, payload.NoReg)

		data := sh.SoapMapper.ToSkrining(get)

		response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "OK", data)
		log.Info("Data berhasil disimpan")
		c.JSON(http.StatusOK, response)
	}
}

// @Summary			Simpan Image Odontogram
// @Description		Untuk menyimpan data gambar odontogram
// @Tags			Odontogram
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			publish-odontogram				body			dto.RequestSavePublishOdontogram		true		"RequestSavePublishOdontogram"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/publish-odontogram	 		[post]
func (sh *SoapHandler) PublisImageOdontogram(c *gin.Context) {
	payload := new(dto.RequestSavePublishOdontogram)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	file := payload.File
	tipe := strings.Split(file.Filename, ".")

	path := fmt.Sprintf("images_odon/%s.%s", payload.NoReg, tipe[1])
	_ = c.SaveUploadedFile(file, path)

	data, err := sh.SoapUseCase.PublishImageOdontogram(c, *payload, path)

	if err != nil {
		log.Info(err.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "OK", data)
	log.Info("Data berhasil disimpan")
	c.JSON(http.StatusOK, response)
}

// @Summary			Upload Image Odontogram
// @Description		Untuk menyimpan data gambar odontogram
// @Tags			Odontogram
// @Produce			json
// @Accept			*/*
// @Param			x-token							path			string										true	"x-token"
// @Param			publish-odontogram				body			dto.RequstSaveImageOdontogram				true		"RequstSaveImageOdontogram"
// @securityDefinitions.apikey ApiKeyAuth
// @Security 		ApiKeyAuth
// @Security		BasicAuth
// @in header
// @name X-Token
// @Success			200							{json}	helper.APIResponse
// @Router			/upload-odontogram	 		[post]
func (sh *SoapHandler) UploadImageOdontogram(c *gin.Context) {
	payload := new(dto.RequstSaveImageOdontogram)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	file := payload.File
	tipe := strings.Split(file.Filename, ".")

	path := fmt.Sprintf("images_odon/%s.%s", payload.NoReg, tipe[1])

	// UPLOAD FILE
	err = c.SaveUploadedFile(file, path)
	if err != nil {
		log.Info(err.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// SIMPAN DATA
	data := dto.ResUploadOdontogram{ImageUrl: path, NoReg: payload.NoReg}

	response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "OK", data)
	log.Info("Data berhasil disimpan")
	c.JSON(http.StatusOK, response)
}

// @Summary			Simpan Anatomi
// @Description		Simpan data anatomi
// @Tags			SOAP
// @Produce			json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200				{object}	soap.Anatomi
// @Param       	saveAnatomi 	body      dto.RequestSaveAnatomi  true  "Request Anatomi"
// @Router			/save-anatomi 	[post]
func (sh *SoapHandler) SaveAnatomi(c *gin.Context) {
	payload := new(dto.RequestSaveAnatomi)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID")

	now := time.Now().Unix()
	s := strconv.Itoa(int(now))
	file := payload.File
	path := fmt.Sprintf("images/anatomi/%s-%s", s, file.Filename)

	err = c.SaveUploadedFile(file, path)
	if err != nil {
		log.Info(err.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// SIMPAN DATA KE DATABASE
	an, err := sh.SoapRepository.SaveAnatomi(c, *payload, path, userID.(string))
	if err != nil {
		log.Info(err.Error())
		response := helper.APIResponseFailure("Gambar gagal diupload", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Data berhasil disimpan", http.StatusOK, "OK", an)
	log.Info("Data berhasil disimpan")
	c.JSON(http.StatusOK, response)
}

// @Summary			Get Anamnesa
// @Description		Get Data Anamnesa
// @Tags			SOAP
// @Produce			json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200				{object}	soap.Anatomi
// @Param       	saveAnatomi 	body      dto.RequestSaveAnatomi  true  "Request Anatomi"
// @Router			/save-anatomi 	[post]
func (sh *SoapHandler) GetAnamnesa(c *gin.Context) {
	payload := new(dto.RequestGetData)
	err := c.ShouldBind(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	data, err := sh.SoapRepository.GetAnamnesa(c, payload.NoReg)

	if err != nil {
		log.Info(err.Error())
		response := helper.APIResponseFailure("Data tidak ditemukan", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("OK", http.StatusOK, "OK", data)
	log.Info("OK")
	c.JSON(http.StatusOK, response)

}

// @Summary			Save Anamnesa
// @Description		Get Data Anamnesa
// @Tags			SOAP
// @Produce			json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success			200				{object}	soap.Anamnesa
// @Param       	saveAnatomi 	body      dto.RequestSaveAnamnesa  true  "Request Anatomi"
// @Router			/save-anatomi 	[post]
func (sh *SoapHandler) SaveAnamnesa(c *gin.Context) {
	payload := new(dto.RequestSaveAnamnesa)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		log.Error(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusCreated, "error", errorMessage)
		c.JSON(http.StatusCreated, response)
		return
	}

	errs := sh.SoapRepository.SaveAnamnesa(c, *payload)

	if errs != nil {
		log.Info(err.Error())
		response := helper.APIResponseFailure("Data tidak ditemukan", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponseFailure("Data berhasil disimpan", http.StatusOK)
	log.Info("OK")
	c.JSON(http.StatusOK, response)

}
