package handler

import (
	"absensi_api/modules/obrolan/dto"
	"absensi_api/modules/obrolan/entity"
	repoUser "absensi_api/modules/user/entity"
	"absensi_api/pkg/helper"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

type ObrolanHandler struct {
	ObrolanRepository entity.OborolanRepository
	OborolanUseCase   entity.OborolanUseCase
	UserRepository    repoUser.UserRepository
	Logging           *logrus.Logger
}

type M map[string]interface{}

const MESSAGE_NEW_USER = "New User"
const MESSAGE_CHAT = "Chat"
const MESSAGE_LEAVE = "Leave"

var connections = make([]*WebSocketConnection, 0)

type SocketPayload struct {
	Message string
}

type SocketResponse struct {
	From    string
	Type    string
	Message string
}

type WebSocketConnection struct {
	*websocket.Conn
	Username string
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func Upgrade(w http.ResponseWriter, r *http.Request) (*websocket.Conn, error) {
	return upgrader.Upgrade(w, r, nil)
}

func (uh *ObrolanHandler) GetInbox(c *gin.Context) {
	userID := c.MustGet("userID").(string)
	user, er := uh.UserRepository.GetUserByIDRepository(userID)

	if er != nil {
		response := helper.APIResponseFailure(er.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	obrolan, err := uh.ObrolanRepository.GetAllInbox(c, user.Nik)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m["list"] = obrolan

	response := helper.APIResponse("Success", http.StatusOK, m)
	c.JSON(http.StatusOK, response)

}

// @Summary			Get Inbox With Read By
// @Description		Endpoint yand menampilkan pesan inbox
// @Tags			Message
// @Success			200								{object}  		[]obrolan.Inbox
// @Accept			json
// @Produce			json
// @Param			auth							body			dto.RequestReadInbox		true	"Request Read Inbox"
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/delete-inbox						[post]
func (uh *ObrolanHandler) DeleteInboxByUser(c *gin.Context) {
	payload := new(dto.RequestReadInbox)
	err := c.ShouldBindJSON(&payload)

	// CEK APAKAH DATA NULL
	if err != nil {
		response := helper.APIResponseFailure("Data tidak valid", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)
	user, er := uh.UserRepository.GetUserByIDRepository(userID)
	if er != nil {
		response := helper.APIResponseFailure(er.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	uh.ObrolanRepository.InsertDeleteInboxByNIK(c, user.Nik, payload.IDInbox)

	m := map[string]any{}
	value, err := uh.ObrolanRepository.GetInboxWithReadBy(c, user.Nik)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m["list"] = value

	response := helper.APIResponse("Success", http.StatusOK, m)
	c.JSON(http.StatusOK, response)
}

// @Summary			Read Inbox By User
// @Description		Endpoint yand menampilkan pesan inbox by user
// @Tags			Message
// @Success			200								{object}  		[]obrolan.Inbox
// @Accept			json
// @Produce			json
// @Param			auth							body			dto.RequestReadInbox		true	"Request Read Inbox"
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/read-inbox						[post]
func (uh *ObrolanHandler) ReadInboxByUser(c *gin.Context) {
	payload := new(dto.RequestReadInbox)
	err := c.ShouldBindJSON(&payload)

	// CEK APAKAH DATA NULL
	if err != nil {
		response := helper.APIResponseFailure("Data tidak valid", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)
	user, er := uh.UserRepository.GetUserByIDRepository(userID)

	if er != nil {
		response := helper.APIResponseFailure(er.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	uh.ObrolanRepository.InsertInboxByNik(c, user.Nik, payload.IDInbox)

	m := map[string]any{}
	value, err := uh.ObrolanRepository.GetInboxWithReadBy(c, user.Nik)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m["list"] = value

	response := helper.APIResponse("Success", http.StatusOK, m)
	c.JSON(http.StatusOK, response)
}

// @Summary			Get Inbox With Read By
// @Description		Endpoint yand menampilkan pesan inbox
// @Tags			Message
// @Produce			json
// @Success			200								{object}  		[]obrolan.Inbox
// @Produce			json
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/inbox				[post]
func (uh *ObrolanHandler) GetInboxWithReadBy(c *gin.Context) {
	userID := c.MustGet("userID").(string)
	user, er := uh.UserRepository.GetUserByIDRepository(userID)

	if er != nil {
		response := helper.APIResponseFailure(er.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	obrolan, err := uh.ObrolanRepository.GetInboxWithReadBy(c, user.Nik)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m["list"] = obrolan

	response := helper.APIResponse("Success", http.StatusOK, m)
	c.JSON(http.StatusOK, response)

}

func (uh *ObrolanHandler) GetInboxWithPagination(c *gin.Context) {

	obrolan := uh.ObrolanRepository.GetInboxWithPagination(c)

	c.JSON(http.StatusOK, obrolan)

}

// @Summary			Message To Customer
// @Description		Endpoint yand mengirimkan data ke customer
// @Tags			Message
// @Produce			json
// @Success			200								{string}  		"Success"
// @Accept			json
// @Produce			json
// @Param			auth							body			dto.RequestObrolan		true	"Request Obrolan"
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/send-message					[post]
func (uh *ObrolanHandler) MessageToCustomer(c *gin.Context) {
	payload := new(dto.RequestObrolan)
	err := c.ShouldBindJSON(&payload)

	// CEK APAKAH DATA NULL
	if err != nil {
		response := helper.APIResponseFailure("Data tidak valid", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// SIMPAN DATA
	uh.ObrolanRepository.SaveMessage(c, *payload)

	response := helper.APIResponseFailure("Ok", http.StatusOK)
	c.JSON(http.StatusOK, response)

}

var conn = map[string]*websocket.Conn{}

var upgrade = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// Send Message
// @Summary			Mengirim Pesan
// @Description		Endpoint yang digunakan untuk mengirim pesan ke customer service rumah sakit
// @Tags			Message
// @Produce			json
// @Success			200								{String}  		"Success"
// @Produce			json
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/message						[get]
func (uh *ObrolanHandler) SendMessage(c *gin.Context) {
	// SEND MESSAGE
	ws, err := upgrade.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println(err)
	}

	for {
		var req dto.Request
		err := ws.ReadJSON(&req)

		if err != nil {
			log.Println(err)
		}

		fmt.Println(req)

		conn[req.From] = ws

		// uh.ObrolanRepository.SaveObrolan(c, req)
		if con, ok := conn[req.To]; ok {
			err := con.WriteJSON(&req)

			if err != nil {
				log.Println(err)
			}

		}
	}
}

// @Summary			Tampilkan Pesan
// @Description		Endpoint yang menampilkan pesan customer
// @Tags			Message
// @Produce			json
// @Success			200								{String}  		"Success"
// @Accept			json
// @Produce			json
// @Param			auth							body			dto.RequestObrolan		true	"Request Obrolan"
// @Failure      	201  							{array}  		helper.FailureResponse
// @Router			/show-message					[post]
func (uh *ObrolanHandler) ShowMessage(c *gin.Context) {

	userID := c.MustGet("userID").(string)
	user, er := uh.UserRepository.GetUserByIDRepository(userID)

	if er != nil {
		response := helper.APIResponseFailure(er.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	obrolan, err := uh.ObrolanRepository.GetDataObrolan(c, user.Nik)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Success", http.StatusOK, obrolan)
	c.JSON(http.StatusOK, response)
}

func (uh *ObrolanHandler) ObrolanWebSocket(c *gin.Context) {
	upgrader.CheckOrigin = func(r *http.Request) bool { return true }

}

var wsupgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}
