package handler

import (
	"absensi_api/modules/accouting/entity"
	"absensi_api/pkg/helper"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ActHandler struct {
	AcctUseCase    entity.AcctUseCase
	AcctRepository entity.AcctRepository
	Logging        *logrus.Logger
	MapperAcct     entity.AccountingMapper
}

func (a *ActHandler) GetLokasiCabang(c *gin.Context) {

	list, err := a.AcctRepository.GetAllCabangRepository()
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

	response := helper.APIResponse("Ok", http.StatusOK, list)
	c.JSON(http.StatusOK, response)

}
