package handler

import (
	"absensi_api/helper"
	"absensi_api/modules/accouting/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ActHandler struct {
	AcctUseCase    entity.AcctUseCase
	AcctRepository entity.AcctRepository
}

func (a *ActHandler) GetLokasiCabang(c *gin.Context) {

	list, err := a.AcctRepository.GetAllCabang(c)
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

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", list)
	c.JSON(http.StatusOK, response)

}
