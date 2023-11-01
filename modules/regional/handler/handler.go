package handler

import (
	"absensi_api/modules/regional/entity"
	"absensi_api/pkg/helper"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type RegionalHandler struct {
	RegionalRepo entity.RegionalRepository
	Logging      *logrus.Logger
}

// @Summary			Get Data Kelurahan Dengan Kecamatan
// @Description		Endpoint yand mendapatkan data Keluarahan dengan Kecamatan
// @Tags			Regional
// @Produce			json
// @Success			200								{object}  		[]regional.KeluarahanModel
// @Failure      	201  							{array}  		helper.FailureResponse
// @Failure      	202  							string  		"Data Kosong"
// @Router			/kelurahan-kec/{namaKecamatan}	[get]
func (dh *RegionalHandler) GetKelurahanByKec(c *gin.Context) {
	namaKec := c.Param("namaKec")
	list, err := dh.RegionalRepo.GetKelurahanByKecRepository(namaKec)
	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(list) == 0 {
		dh.Logging.Info("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary			Get Data Kabupaten dan kecamatan
// @Description		Endpoint yand mendapatkan data kabupaten dan kecamatan
// @Tags			Regional
// @Produce			json
// @Success			200					{object}  	 []regional.KecAndKab
// @Failure      	201  				{array}  	helper.FailureResponse
// @Failure      	202  				string  	"Data Kosong"
// @Router			/kecamatan-kab/{namaKab}	[get]
func (dh *RegionalHandler) GetKabAndKec(c *gin.Context) {
	namaKab := c.Param("namaKab")
	list, err := dh.RegionalRepo.GetKabAndKecRepository(namaKab)
	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(list) == 0 {
		dh.Logging.Info("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary			Get Data Provinsi Dan Kabupaten
// @Description		Endpoint yand mendapatkan data provinsi dan kabupaten
// @Tags			Regional
// @Produce			json
// @Success			200					{object}  	 []regional.ProvAndKab
// @Failure      	201  				{array}  	helper.FailureResponse
// @Failure      	202  				string  	"Data Kosong"
// @Router			/prov-kab/{namaProvinsi}}	[get]
func (dh *RegionalHandler) GetProvAndKab(c *gin.Context) {
	namaProv := c.Param("namaProv")
	list, err := dh.RegionalRepo.GetProvAndKabRepository(namaProv)

	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(list) == 0 {
		dh.Logging.Info("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info(response)
	c.JSON(http.StatusOK, response)
}

// @Summary			Get All Provinsi
// @Description		Endpoint yand digunakan untuk mendapatkan data provinsi
// @Tags			Regional
// @Produce			json
// @Success			200				{object}  	[]regional.Provinsi
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/provinsi 	[get]
func (dh *RegionalHandler) GetAllProvinsi(c *gin.Context) {

	list, err := dh.RegionalRepo.GetAllProvinsiRepository()
	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(list) == 0 {
		msg := "Data provinsi kosong"
		dh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *RegionalHandler) GetKabupaten(c *gin.Context) {
	idProv := c.Param("idProv")
	list, err := dh.RegionalRepo.GetAllKabupatenByProvRepository(idProv)
	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}
	if len(list) == 0 {
		msg := "Data kabupaten kosong"
		dh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *RegionalHandler) GetKecamatan(c *gin.Context) {
	idKab := c.Param("idKab")
	list, err := dh.RegionalRepo.GetAllKecamatanByKabRepository(idKab)

	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}
	if len(list) == 0 {
		msg := "Data kecamatan kosong"
		dh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)

}
func (dh *RegionalHandler) GetKelurahan(c *gin.Context) {
	idKec := c.Param("idKec")
	list, err := dh.RegionalRepo.GetAllKelurahanByKecRepository(idKec)

	if err != nil {
		dh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}
	if len(list) == 0 {
		msg := "Data kelurahan kosong"
		dh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, list)
	dh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)

}
