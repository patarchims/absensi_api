package handler

import (
	"absensi_api/app/rest"
	"absensi_api/helper"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type UserHandler struct {
	UserUseCase    entity.UserUseCase
	UserMapperImpl entity.IUserMapper
	UserRepository entity.UserRepository
}

// @Summary			Login User
// @Description		Login user
// @Tags			User
// @Accept			json
// @Produce			json
// @Param			login-user			body		dto.RequestLoginEmailAndPassword		true	"RequestLoginEmailAndPassword"
// @Success			200					{object}	dto.UsersResponse
// @Router			/login/ [get]
func (uh *UserHandler) SignInWithUsernameAndPassword(c *gin.Context) {
	payload := new(dto.RequestLoginEmailAndPassword)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		errorss := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errorss}
		logrus.Error(errorMessage)
		response := helper.APIResponse("Login gagal", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	//  FIND EMAIL USER
	email, _ := uh.UserRepository.SearchUsers(c, payload.Email)

	if email.Email == "" {
		logrus.Info("Email tidak ditemukan")
		response := helper.APIResponseFailure("Email tidak ditemukan", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	login, err := uh.UserUseCase.SignInEmailWithPassword(c, *payload)

	if err != nil || login.Email == "" {
		logrus.Error(err)
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if login.UserStatus == "deactivated" {
		message := fmt.Sprintf("User tidak aktif%s, \nharap memasukkan kode verifikasi yang telah \ndikirimkan ke email Anda", "")
		logrus.Info(message)
		response := helper.APIResponseFailure(message, http.StatusNonAuthoritativeInfo)
		c.JSON(http.StatusNonAuthoritativeInfo, response)
		return
	}

	pelayanan, _ := uh.UserRepository.GetKPelayananByKode(c, login.KodeModul)
	token, _ := rest.GenerateTokenUser(login)
	mapperSendOTP := uh.UserMapperImpl.ToUserResponse(login, token["token"], token["refresh_token"], pelayanan)

	response := helper.APIResponse("Login berhasil", http.StatusOK, "OK", mapperSendOTP)
	logrus.Info("Login berhasil")
	c.JSON(http.StatusOK, response)
}

func (uh *UserHandler) SignInWithDevices(c *gin.Context) {
	payload := new(dto.RequesLoginWithDevices)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	signIn, errs := uh.UserUseCase.SignInUserWithDevices(c, *payload)

	if errs != nil || signIn.Nik == "" {
		logrus.Error(err)
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// mapper user
	pelayanan, _ := uh.UserRepository.GetKPelayananByKode(c, signIn.KodeModul)
	token, _ := rest.GenerateTokenUser(signIn)
	mapperSendOTP := uh.UserMapperImpl.ToUserResponse(signIn, token["token"], token["refresh_token"], pelayanan)
	response := helper.APIResponse("Login berhasil", http.StatusOK, "OK", mapperSendOTP)
	logrus.Info("Login berhasil")
	c.JSON(http.StatusOK, response)
}

func (uh *UserHandler) SendOTP(c *gin.Context) {
	payload := new(dto.RegisterUser)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	kodeOtp, errs := uh.UserUseCase.RegisterUser(c, *payload)

	if errs != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	mapperSendOTP := uh.UserMapperImpl.ToSendOTP(kodeOtp, payload.Email, *payload)
	message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s", payload.Email)
	logrus.Info(message)
	response := helper.APIResponse(message, http.StatusOK, "OK", mapperSendOTP)
	c.JSON(http.StatusOK, response)
}

// @Summary		Create Account User
// @Description	Mencari detail karyawan
// @Tags			User
// @Accept			json
// @Produce		json
// @Param			createAccount		body		dto.CreateAccountUser		true	"Create Account User Request"
// @Success		200		{object}	user.DataUsers
// @Router			/register-user/ [get]
func (uh *UserHandler) CreateAccountUser(c *gin.Context) {
	payload := new(dto.CreateAccountUser)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	data, err := uh.UserUseCase.CreateUserAndSendOTP(c, *payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	message := fmt.Sprintf("Kode verifikasi berhasil dikirim ke email %s", data.Email)

	response := helper.APIResponse(message, http.StatusOK, "OK", data)
	logrus.Info("OK")
	c.JSON(http.StatusOK, response)

}

func (uh *UserHandler) CreateAccount(c *gin.Context) {
	payload := new(dto.CreateUserAccount)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	value, errs := uh.UserUseCase.CreateAccountUser(c, *payload)
	if errs != nil || value.Nik == "" {
		logrus.Error(err)
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponseFailure("User berhasil diregistrasi", http.StatusOK)
	logrus.Info("User berhasil diregistrasi")
	c.JSON(http.StatusOK, response)

}

// @Summary		Sendo OTP
// @Description	User yang didaftarkan dalam keadaan tidak aktif /nlalu dapat diverifikasi dengan endpoint berikut ini
// @Tags			User
// @Accept			json
// @Produce		json
// @Param			activated_code		path		string		true	"activated_code"
// @Success		200		{object}	dto.UserOTPStatus
// @Router			/send-otp/ [get]
func (uh *UserHandler) RegisterUser(c *gin.Context) {
	payload := new(dto.RegisterUser)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	kodeOtp, errs := uh.UserUseCase.RegisterUser(c, *payload)

	if errs != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	mapperSendOTP := uh.UserMapperImpl.ToSendOTP(kodeOtp, payload.Email, *payload)
	message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s", payload.Email)
	response := helper.APIResponse(message, http.StatusOK, "OK", mapperSendOTP)
	logrus.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Verifikasi Kode OTP
// @Description	User yang didaftarkan dalam keadaan tidak aktif /nlalu dapat diverifikasi dengan endpoint berikut ini
// @Tags			User
// @Accept			json
// @Produce		json
// @Param			kode_otp		path		string		true	"kode_otp"
// @Param			email		path		string		true	"email"
// @Success		200		{object}	user.OTPUser
// @Router			/verify-otp/ [get]
func (uh *UserHandler) VerifyOTP(c *gin.Context) {
	payload := new(dto.VerifyOTP)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// VERIFIKASI OTP
	otpUser, errs := uh.UserRepository.OTPVerify(c, *payload)
	if errs != nil || len(otpUser.Email) == 0 {
		logrus.Error(err)
		response := helper.APIResponseFailure("Verifikasi OTP Gagal", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	now := time.Now().Unix()

	if int64(otpUser.Exp) < int64(now) {
		logrus.Info("Kode OTP \ntelah expired")
		response := helper.APIResponseFailure("Kode OTP \ntelah expired", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Verifikasi kode OTP\nberhasil", http.StatusOK, "Ok", otpUser)
	logrus.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Session User
// @Description	User memiliki session dalam masa aktif token user
// @Tags			User
// @Produce		json
// @Accept			*/*
// @Param			x-token		path		string		true	"x-token"
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success		200		{object}	dto.UsersResponse
// @Router			/session/ [get]
func (uh *UserHandler) Session(c *gin.Context) {
	payload := new(dto.RequestCheckToken)
	err := c.ShouldBindHeader(&payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID")
	valueUser, err := uh.UserRepository.GetUsersByID(c, userID.(string))
	if err != nil || valueUser.Nik == "" {
		logrus.Error(err)
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// mapper user
	// Get Current User
	pelayanan, _ := uh.UserRepository.GetKPelayananByKode(c, valueUser.KodeModul)
	token, _ := rest.GenerateTokenUser(valueUser)
	mapperSendOTP := uh.UserMapperImpl.ToUserResponse(valueUser, token["token"], token["refresh_token"], pelayanan)
	response := helper.APIResponse("OK", http.StatusOK, "OK", mapperSendOTP)
	logrus.Info("OK")
	c.JSON(http.StatusOK, response)

}

// @Summary		Cari Karyawan
// @Description	Mencari detail karyawan
// @Tags			Karyawan
// @Accept			json
// @Produce		json
// @Param			params		path		string		true	"Params"
// @Success		200		{object}	user.Kemploye
// @Router			/cari-karyawan/ [get]
func (uh *UserHandler) CariKaryawan(c *gin.Context) {
	payload := new(dto.RequestSearchKaryawan)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		logrus.Error(err)
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Data gagal diproses", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	keploye, errs := uh.UserRepository.GetKemploye(c, payload.Params)

	if errs != nil || keploye.Idk == "" {
		logrus.Info("Karyawan tidak ditemukan")
		response := helper.APIResponseFailure("Karyawan tidak ditemukan", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if keploye.Filephoto == "" || keploye.Filephoto == "-" {
		logrus.Info("Foto Kosong")
		keploye.Filephoto = "images/default_image.png"
	}

	response := helper.APIResponse("OK", http.StatusOK, "OK", keploye)
	logrus.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary			Verifikasi User
// @Description		User yang didaftarkan dalam keadaan tidak aktif /nlalu dapat diverifikasi dengan endpoint berikut ini
// @Tags			User
// @Accept			json
// @Produce			json
// @Param			activated_code		path		string		true	"activated_code"
// @Success			200		{object}	dto.UsersResponse
// @Router			/verifikasi-user/ [get]
func (uh *UserHandler) ActivatedCode(c *gin.Context) {
	payload := new(dto.RequestActivatedCode)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		logrus.Error(err)
		errors := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errors}
		response := helper.APIResponse("Active code", http.StatusAccepted, "error", errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	// CARI USER DENGAN ACTIVATED CODE
	dataUser, er := uh.UserUseCase.ActivatedCodeUser(c, *payload)

	if er != nil {
		logrus.Error(er)
		response := helper.APIResponseFailure(er.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// cari pelayanan
	uh.UserRepository.UpdateUserActive(c, payload.ActivatedCode)
	pelayanan, _ := uh.UserRepository.GetKPelayananByKode(c, dataUser.KodeModul)

	token, _ := rest.GenerateTokenUser(dataUser)
	dataUser.UserStatus = "activated"
	mapperSendOTP := uh.UserMapperImpl.ToUserResponse(dataUser, token["token"], token["refresh_token"], pelayanan)
	response := helper.APIResponse("User berhasil diaktivasi", http.StatusOK, "OK", mapperSendOTP)
	logrus.Info("User berhasil diaktivasi")
	c.JSON(http.StatusOK, response)

}
