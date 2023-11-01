package handler

import (
	"absensi_api/modules/pelayanan/dto"
	"absensi_api/modules/pelayanan/entity"
	user "absensi_api/modules/user/entity"
	"absensi_api/pkg/helper"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type PelayananHandler struct {
	PelayananRepo  entity.PelayanaRepository
	UserRepository user.UserRepository
	Logging        *logrus.Logger
}

// DATA PELAYANAN POLIKLINIK
// @Summary			Get Data Pelayanan Poliklinik
// @Description		Endpoint yand digunakan mendapatkan pelayanan poliklinik dengan parameter allow_book, dimana di izinkan dibooking
// @Tags			Poliklinik
// @Produce			json
// @Success			200			{object}  	[]pelayanan.KPelayanan
// @Failure      	202  		{string}  	"Data poli kosong"
// @Failure      	201  		{array}  	helper.FailureResponse
// @Failure      	500  		{array}  	helper.FailureResponse
// @Router			/pelayanan-book		[get]
func (dh *PelayananHandler) GetPelayananAllowBook(c *gin.Context) {
	listPoli, err := dh.PelayananRepo.GetPelayananByAllowRepository()
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		response := helper.APIResponseFailure("Data poli kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, listPoli)
	c.JSON(http.StatusOK, response)
}

// DATA PELAYANAN POLIKLINIK
// @Summary			Get Data Pelayanan Poliklinik
// @Description		Endpoint yand digunakan mendapatkan data pelayanan poliklinik
// @Tags			Poliklinik
// @Produce			json
// @Success			200			{object}  	[]pelayanan.KPelayanan
// @Failure      	202  		{string}  	"Data poli kosong"
// @Failure      	201  		{array}  	helper.FailureResponse
// @Failure      	500  		{array}  	helper.FailureResponse
// @Router			/pelayanan		[get]
func (dh *PelayananHandler) GetAllPoli(c *gin.Context) {

	listPoli, err := dh.PelayananRepo.GetAllPoliRepository()
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		response := helper.APIResponseFailure("Data poli kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, listPoli)
	c.JSON(http.StatusOK, response)
}

// func (dh * PelayananHandler)

// RIWAYAT HASIL RADIOLOGI\
// RIWAYAT HASIL LAB
// @Summary			Riwayat Hasil Radiologi
// @Description		Endpoint yang digunakan untuk melihat riwayat radiologi
// @Tags			Pelayanan
// @Produce			json
// @Success			200									{Object}  		[]pelayanan.DPenmlablain
// @Produce			json
// @Param			riwayat-lab							body			dto.RequestPelayanan		true	"RequestPelayanan"
// @Produce			json
// @Failure      	201  								{array}  		helper.FailureResponse
// @Router			/hasil-radiologi					[get]
func (dh *PelayananHandler) RiwayatHasilRadiologiWithToken(c *gin.Context) {
	userID := c.MustGet("userID").(string)
	user, err := dh.UserRepository.GetUserByIDRepository(userID)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	listRadio, err := dh.PelayananRepo.GetHasilRadiologiByIDRepository(user.Norm)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listRadio) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, listRadio)
	c.JSON(http.StatusOK, response)
}

// RIWAYAT HASIL RADIOLOGI\
// RIWAYAT HASIL LAB
// @Summary			Riwayat Hasil Radiologi With Nomor Rekam Medis
// @Description		Endpoint yang digunakan untuk melihat riwayat radiologi dengan nomor rekam medis
// @Tags			Pelayanan
// @Produce			json
// @Success			200									{Object}  		[]pelayanan.DPenmlablain
// @Produce			json
// @Param			riwayat-lab							body			dto.RequestPelayanan		true	"RequestPelayanan"
// @Produce			json
// @Failure      	201  								{array}  		helper.FailureResponse
// @Router			/hasil-radiologi-v1					[post]
func (dh *PelayananHandler) RiwayatHasilRadiologiWithNorm(c *gin.Context) {
	// DAPATKAN RESPONSE NORM
	payload := new(dto.RequestPelayanan)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	listRadio, err := dh.PelayananRepo.GetHasilRadiologiByIDRepository(payload.Norm)
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listRadio) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}
	m["list"] = listRadio

	response := helper.APIResponse("Ok", http.StatusOK, m)
	c.JSON(http.StatusOK, response)
}

// @Summary			Riwayat Billing Pasien
// @Description		Endpoint yang digunakan untuk mengirim pesan ke customer service rumah sakit
// @Tags			Pelayanan
// @Produce			json
// @Success			200								{String}  		"Success"
// @Produce			json
// @Param			riwayat-billing-pasien			body			dto.RequestPelayanan		true	"RequestPelayanan"
// @Produce			json
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/riwayat-billing						[post]
func (dh *PelayananHandler) RiwayatBilling(c *gin.Context) {
	payload := new(dto.RequestPelayanan)
	er := c.ShouldBindJSON(&payload)

	if er != nil {
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	list, errs := dh.PelayananRepo.GetHistoryBillingRepository(payload.Norm)

	if errs != nil {
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(list) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m["list"] = list

	response := helper.APIResponse("Ok", http.StatusOK, m)
	c.JSON(http.StatusOK, response)

}

func (dh *PelayananHandler) HistoryBilling(c *gin.Context) {
	payload := new(dto.RequestPelayanan)
	er := c.ShouldBindJSON(&payload)

	if er != nil {
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	list, errs := dh.PelayananRepo.GetHistoryRepository(payload.Norm)

	if errs != nil {
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}
	m["list"] = list

	response := helper.APIResponse("Ok", http.StatusOK, m)
	c.JSON(http.StatusOK, response)

}

// @Summary			Riwayat Pasien
// @Description		Endpoint yang digunakan untuk melihat riwayat billing pelayanan pasien
// @Tags			Pelayanan
// @Produce			json
// @Success			200								{String}  		"Success"
// @Produce			json
// @Param			riwayat-billing-pasien			body			dto.RequestPelayanan		true	"RequestPelayanan"
// @Produce			json
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/billing						[post]
func (dh *PelayananHandler) RiwayatBillingPasien(c *gin.Context) {
	payload := new(dto.RequestPelayanan)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	list, err := dh.PelayananRepo.GetRiwayatBillingRepository(payload.Norm)
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(list) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m["list"] = list

	response := helper.APIResponse("Ok", http.StatusOK, m)
	c.JSON(http.StatusOK, response)
}

// @Summary			Riwayat Pasien
// @Description		Endpoint yang digunakan untuk melihat riwayat billing pelayanan pasien
// @Tags			Pelayanan
// @Produce			json
// @Success			200								{String}  		"Success"
// @Produce			json
// @Param			riwayat-billing-pasien			body			dto.RequestPelayanan		true	"RequestPelayanan"
// @Produce			json
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/billing						[get]
func (dh *PelayananHandler) RiwayatPelayananPasien(c *gin.Context) {
	payload := new(dto.RequestPelayanan)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	list, err := dh.PelayananRepo.GetRiwayatPelayananDRegisterRepository(payload.Norm)
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(list) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m["list"] = list

	response := helper.APIResponse("Ok", http.StatusOK, m)
	c.JSON(http.StatusOK, response)

}

// RIWAYAT HASIL LAB
// @Summary			Riwayat Hasil Lab Pasien Bedasarkan ID
// @Description		Endpoint yang digunakan untuk melihat riwayat Hasil laboratorium pasien
// @Tags			Pelayanan
// @Produce			json
// @Success			200								{String}  		"Success"
// @Produce			json
// @Param			riwayat-lab						body			dto.RequestPelayanan		true	"RequestPelayanan"
// @Produce			json
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/hasil-lab						[post]
func (dh *PelayananHandler) RiwayatHasilLabByID(c *gin.Context) {
	payload := new(dto.RequestPelayanan)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	list, err := dh.PelayananRepo.GetPenLabByIDRepository(payload.Norm)
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(list) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m["list"] = list

	response := helper.APIResponse("Ok", http.StatusOK, m)
	c.JSON(http.StatusOK, response)

}
