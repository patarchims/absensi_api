package handler

import (
	"absensi_api/modules/dokter/dto"
	"absensi_api/modules/dokter/entity"
	"absensi_api/pkg/helper"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type DokterHandler struct {
	DokterRepo entity.DokterRepository
	Logging    *logrus.Logger
}

func (dh *DokterHandler) GetAllDokter(c *gin.Context) {
	value, err := dh.DokterRepo.GetAllDokterRepository()
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, value)
	c.JSON(http.StatusOK, response)
}

// @Summary			Cari Dokter dengan kode Poli
// @Description		Endpoint yand digunakan untuk mencari data dokter dengan kode poli
// @Tags			Library
// @Produce			json
// @Success			200						{object}  	helper.Response
// @Failure      	201  					{array}  	helper.FailureResponse
// @Accept			json
// @Param			data-dokter					body		dto.RequestCariDokter		true	"RequestCariDokter"
// @Router			/daftar-dokter			[post]
func (dh *DokterHandler) CariDokterByKdPoli(c *gin.Context) {

	payload := new(dto.RequestCariDokter)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Nik belum diisi", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	listDokter, err := dh.DokterRepo.CariDokterByKdPoliRepository(*payload)
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listDokter) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, listDokter)
	c.JSON(http.StatusOK, response)
}

// @Summary			Get All Informasi
// @Description		Endpoint yand digunakan untuk all informasi
// @Tags			Library
// @Produce			json
// @Success			200					{object}  	helper.Response
// @Failure      	201  				{array}  	helper.FailureResponse
// @Router			/informasi			[get]
func (dh *DokterHandler) GetAllInformasi(c *gin.Context) {

	value, err := dh.DokterRepo.GetAllInformasiRepository()
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("OK", http.StatusOK, value)
	c.JSON(http.StatusOK, response)
}

// @Summary			Get Informasi Kamarbangsal
// @Description		Endpoint yand digunakan untuk mendapatkan data informasi kamar bangsal
// @Tags			Library
// @Produce			json
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/kamar-bangsal		[get]
func (dh *DokterHandler) GetKamarBangsal(c *gin.Context) {
	value, err := dh.DokterRepo.GetAllKBangsalRepository()
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("OK", http.StatusOK, value)
	c.JSON(http.StatusOK, response)
}

// @Summary			Get Data Dokter
// @Description		Endpoint yand digunakan untuk mendapatkan data dokter
// @Tags			Library
// @Produce			json
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/dokter			[get]
func (dh *DokterHandler) DataDokter(c *gin.Context) {
	value, err := dh.DokterRepo.DataDokterRepository()
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("OK", http.StatusOK, value)
	c.JSON(http.StatusOK, response)
}
