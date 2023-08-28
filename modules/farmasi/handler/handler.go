package handler

import (
	"absensi_api/modules/farmasi/dto"
	"absensi_api/modules/farmasi/entity"
	"absensi_api/modules/farmasi/mapper"
	"absensi_api/modules/telegram"
	"absensi_api/pkg/helper"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type FarmasiHandler struct {
	FarmasiUseCase    entity.FarmasiUseCase
	FarmasiRepository entity.FarmasiRepository
	IFarmasiMapper    mapper.IFarmasiMapper
	Logging           *logrus.Logger
}

// SERVICES POST STATUS ANTREAN
// @Summary			Ambil Antrean Farmasi
// @Description		Ambil Antrean Farmasi
// @Tags			Antrean Farmasi
// @Accept			json
// @Produce			json
// @Security BasicAuth
// @Param			antrian-farmasi	body		dto.GetAntreanFarmasiRequest	true	"GetAntreanFarmasiRequest"
// @Success			200				{object}  	dto.AmbilAntreanFarmasiResponse
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/ambil-antrean-farmasi	[post]
func (ah *FarmasiHandler) AmbilAntreanFarmasi(c *gin.Context) {

	payload := new(dto.GetAntreanFarmasiRequest)
	err := c.ShouldBindJSON(&payload)
	data, _ := json.Marshal(payload)

	// CEK APAKAH DATA NULL
	if err != nil {
		response := helper.APIResponseFailure("Data tidak boleh ada yang null!", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		telegram.RunFailureMessage("AMBIL ANTREAN FARMASI", response, c, data)
		return
	}

	// AMBIL ANTREAN USECASE
	farmasi, err := ah.FarmasiUseCase.AmbilAntreanFarmasi(c, *payload)
	if err != nil || farmasi.JenisResep == "" {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		telegram.RunFailureMessage("AMBIL ANTREAN FARMASI", response, c, data)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", farmasi)
	telegram.RunSuccessMessage("AMBIL ANTREAN FARMASI", response, c, data)
	c.JSON(http.StatusOK, response)

}

// @Summary			Status Antrean Farmasi
// @Description		Status Antrean Farmasi
// @Tags			Antrean Farmasi
// @Accept			json
// @Produce			json
// @Security BasicAuth
// @Param			status-antrean-farmasi			body		dto.GetAntreanFarmasiRequest	true	"GetAntreanFarmasiRequest"
// @Success			200						{object}  	dto.StatusAntreanFarmasiResponse
// @Failure      	201  					{array}  	helper.FailureResponse
// @Router			/status-antrean-farmasi	[post]
func (ah *FarmasiHandler) StatusAntreanFarmasi(c *gin.Context) {
	payload := new(dto.GetAntreanFarmasiRequest)
	err := c.ShouldBindJSON(&payload)
	data, _ := json.Marshal(payload)

	// CEK APAKAH DATA NULL
	if err != nil {
		response := helper.APIResponseFailure("Data tidak boleh ada yang null!", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		telegram.RunFailureMessage("STATUS ANTREAN FARMASI", response, c, data)
		return
	}

	status, err := ah.FarmasiUseCase.StatusAntreanFarmasi(c, *payload)
	if err != nil || status.JenisResep == "" {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		telegram.RunFailureMessage("STATUS ANTREAN FARMASI", response, c, data)
		return
	}

	// MAPPER
	response := helper.APIResponse("Ok", http.StatusOK, "Ok", status)
	telegram.RunSuccessMessage("STATUS ANTREAN FARMASI", response, c, data)
	c.JSON(http.StatusOK, response)

}
