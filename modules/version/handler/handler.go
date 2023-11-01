package handler

import (
	"absensi_api/modules/version/entity"
	"absensi_api/pkg/helper"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type VersionHandler struct {
	VersionRepo entity.VersionRepository
	Logging     *logrus.Logger
}

// @Summary			Get Data Versin
// @Description		Endpoint yand digunakan untuk mendapatkan data versi aplikasi mobile admisi
// @Tags			Library
// @Produce			json
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/version		[get]
func (uh *VersionHandler) GetVersion(c *gin.Context) {

	value, errs := uh.VersionRepo.GetVersionRepository()

	if errs != nil {
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		uh.Logging.Info(response)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, value)
	uh.Logging.Info(response)
	c.JSON(http.StatusOK, response)
}
