package handler

import (
	"absensi_api/helper"
	"absensi_api/modules/antrean/dto"
	"absensi_api/modules/antrean/entity"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type AntreanHandler struct {
	AntreanUseCase    entity.AntreanUseCase
	AntreanRepository entity.AntreanRepository
}

// @Summary		Get Data Booking Kamar
// @Description	Data booking kamar
// @Tags			Antrean
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success		200		{object}	[]antrean.BookKamar
// @Success		202
// @Router			/bookKamar/ [get]
func (ah *AntreanHandler) BookKamar(c *gin.Context) {
	value, err := ah.AntreanRepository.GetBookKamar(c)

	if err != nil || len(value) == 0 {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	if len(value) == 0 {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m["list"] = value
	response := helper.APIResponse("Ok", http.StatusOK, "Ok", m)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Get Data Antrean Resep
// @Description	Data antrean resep
// @Tags			Antrean
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success		200		{object}	[]antrean.AntreanResep
// @Router			/anteranResep [get]
func (ah *AntreanHandler) GetAntreanResep(c *gin.Context) {
	value, err := ah.AntreanRepository.GetAntreanResep(c)

	if err != nil || len(value) == 0 {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	if len(value) == 0 {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m["list"] = value
	response := helper.APIResponse("Ok", http.StatusOK, "Ok", m)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Data Antrean Pasien
// @Description	Data master Antrean Pasien
// @Tags			Antrean
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success		200		{object}	[]antrean.AntrianPasien
// @Router			/list-antrean-pasien [get]
func (ah *AntreanHandler) GetAntreanPasien(c *gin.Context) {
	userID := c.MustGet("userID").(string)
	value, err := ah.AntreanRepository.GetAntreanPasien(c, userID)

	if err != nil || len(value) == 0 {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}

	if len(value) == 0 {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m["list"] = value

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", m)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Data Detail Pasien
// @Description	Data detail pasien
// @Tags			Antrean
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Param			no_rm		path		string		true	"no_rm"
// @Success		200		{object}	[]antrean.AntrianPasien
// @Router			/detail-pasien [post]
func (ah *AntreanHandler) GetDetailPasien(c *gin.Context) {
	payload := new(dto.RequestNorm)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		log.Error().Msg(err.Error())
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Detail pasien", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m := map[string]any{}

	value, err := ah.AntreanRepository.GetDetailPasien(c, payload.NoRM)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}
	riwayat, errs := ah.AntreanRepository.GetRiwayatPasien(c, payload.NoRM)

	if errs != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(riwayat) > 0 {
		log.Info().Msg("Riwayat kosong")
		m["riwayat"] = riwayat
	} else {
		m["riwayat"] = []string{}
	}

	m["pasien"] = value

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", m)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)

}
