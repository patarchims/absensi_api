package handler

import (
	"absensi_api/app/rest"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
	"absensi_api/pkg/constant"
	"absensi_api/pkg/helper"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	UserUseCase    entity.UserUseCase
	UserMapperImpl entity.IUserMapper
	UserRepository entity.UserRepository
	Logging        *logrus.Logger
}

// @Summary			Get Data Debitur
// @Description		Endpoint yand digunakan untuk mendapatkan data debitur
// @Tags			Library
// @Produce			json
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/debitur		[get]
func (uh *UserHandler) Debitur(c *gin.Context) {
	debitur, err := uh.UserRepository.GetDebiturRepository()

	if err != nil {
		uh.Logging.Error("Data tidak ditemukan")
		response := helper.APIResponseFailure("Data tidak ditemukan", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(debitur) == 0 {
		uh.Logging.Info("Data Kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, debitur)
	uh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary			Create New Password By NIK
// @Description		Endpoint yand digunakan untuk membuat password baru dengan NIK user
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth			body		dto.CreateNewPasswordByNIK		true	"Request Create New Password By NIK"
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/create-new-password	[post]
func (uh *UserHandler) CreateNewPasswordByNIK(c *gin.Context) {
	payload := new(dto.CreateNewPasswordByNIK)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		msg := "Data tidak boleh kosong"
		uh.Logging.Error(msg)
		response := helper.APIResponseFailure(msg, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(payload.NewPassword) < 5 {
		message := fmt.Sprintf("Password terdiri setidaknya 6(enam) karakter %s", "")
		uh.Logging.Info(message)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	passwordHash, _ := bcrypt.GenerateFromPassword([]byte(payload.NewPassword), bcrypt.MinCost)

	// UPDATE PASSWORD USER BY NIK
	errs := uh.UserRepository.UpdatePasswordUserByNIKRepository(string(passwordHash), payload.Nik)
	if errs != nil {
		message := fmt.Sprintf("Password gagal diubah %s", "")
		uh.Logging.Info(message)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	message := fmt.Sprintf("Password berhasil dibuat%s,", "")
	response := helper.APIResponseFailure(message, http.StatusOK)
	uh.Logging.Info(message)
	c.JSON(http.StatusOK, response)
}

// @Summary			Change Password
// @Description		Endpoint yand digunakan untuk mengubah password
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth			body		dto.RequestUpdatePassword		true	"Request Change Password"
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/change-password	[post]
func (uh *UserHandler) ChangePassword(c *gin.Context) {
	payload := new(dto.RequestUpdatePassword)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		uh.Logging.Error(constant.DataKosong)
		response := helper.APIResponseFailure(constant.DataKosong.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	// CHECK APAKAH PASSWORD SEBELUMNYA SAMA DENGAN PASSWORD REQUEST
	errq := uh.UserUseCase.ChangePasswordUsecase(userID, payload.NewPassword, payload.OldPassword)

	if errq != nil {
		response := helper.APIResponseFailure(errq.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	message := fmt.Sprintf("Password berhasil diubah%s,", "")

	uh.Logging.Info(message)
	response := helper.APIResponseFailure(message, http.StatusOK)
	c.JSON(http.StatusOK, response)
}

// ABSENSI
// @Summary			History Absensi
// @Description		Endpoint yang digunakan untuk history absensi
// @Tags			Absensi
// @Accept			json
// @Produce			json
// @Param			history-absensi	body		dto.RequestHistoryAbsensi		true	"RequestHistoryAbsensi"
// @Success			200				{object}  	[]user.Absensi
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/history-absen	[post]
func (uh *UserHandler) HistoryAbsen(c *gin.Context) {
	payload := new(dto.RequestHistoryAbsensi)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		uh.Logging.Error(constant.DataKosong)
		response := helper.APIResponseFailure(constant.DataKosong.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	riwayat, err := uh.UserRepository.RiwayatAbsenRepository(userID, *payload)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(riwayat) == 0 {
		uh.Logging.Error(constant.DataKosong)
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	} else {
		uh.Logging.Info("OK")
		response := helper.APIResponse("Ok", http.StatusOK, riwayat)
		c.JSON(http.StatusOK, response)
	}
}

func (uh *UserHandler) CheckToken(c *gin.Context) {
	payload := new(dto.RequestCekTokenHeader)
	err := c.ShouldBindHeader(&payload)

	if err != nil {
		uh.Logging.Error(constant.TokenKosong)
		response := helper.APIResponseFailure(constant.TokenKosong.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)
	// CHECK SHIFT USER HARI INI
	shiftUser, _ := uh.UserRepository.GetShiftRepository(userID)

	m := map[string]any{}

	user, exist := uh.UserRepository.GetByIDRepository(userID)
	instansi, _ := uh.UserRepository.IntansiUserRepository()

	if exist != nil {
		uh.Logging.Info(constant.UserExpired)
		response := helper.APIResponseFailure(constant.UserExpired.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}
	user.Shift = shiftUser.Sift
	mapperPayload := uh.UserMapperImpl.ToUserModel(user)
	m["instansi"] = instansi
	m["users"] = mapperPayload

	response := helper.APIResponse("Ok", http.StatusOK, m)
	uh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)

}

func (uh *UserHandler) UserSession(c *gin.Context) {
	// GET USER ID DARI TOKEN
	userID := helper.GetUserIDByToken(c)
	user, err := uh.UserUseCase.UserSersionUsecase(userID)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, user)
	uh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary			Session
// @Description		Endpoint yand digunakan untuk mendapatkan keadaan session user saat ini
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth			body		dto.RequestCekTokenHeader		true	"Request Lupa Password"
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/session 	[post]
func (uh *UserHandler) Session(c *gin.Context) {
	payload := new(dto.RequestCekTokenHeader)
	err := c.ShouldBindHeader(&payload)

	if err != nil {
		uh.Logging.Error(constant.TokenKosong)
		response := helper.APIResponseFailure(constant.TokenKosong.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	// GET STATU USER
	user, exist := uh.UserRepository.GetUserByIDRepository(userID)

	if exist != nil || user.Nik == "" {
		uh.Logging.Info(exist.Error())
		response := helper.APIResponseFailure(exist.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}

	if user.Status == "Karyawan" {
		// AMBIL DATA DARI TABLE KEMPLOYE
		karyawan, _ := uh.UserRepository.CariKaryawanByNIKRepository(user.Nik)

		// Generate TOKEN
		// CHECK SHIFT USER HARI INI
		shiftUser, _ := uh.UserRepository.GetShiftByNIKRepository(user.Nik)

		token, _ := rest.GenerateTokenUser(user)
		instansi, _ := uh.UserRepository.IntansiUserRepository()
		karyawan.Token = token["token"]
		karyawan.Shift = shiftUser.Sift

		karyawan.RefreshToken = token["refresh_token"]
		if karyawan.Filephoto == "" {
			karyawan.Filephoto = "images/default_image.png"
		}

		// Add Abasensi
		alamat, _ := uh.UserRepository.GetAlamatRepository(user.Alamat)

		m["status"] = "Karyawan"
		m["users"] = karyawan
		m["instansi"] = instansi
		m["alamat"] = alamat

	}

	if user.Status == "Pasien" {
		pasien, _ := uh.UserRepository.CariPasienByNIKRepository(user.Nik)
		token, _ := rest.GenerateTokenUser(user)
		instansi, _ := uh.UserRepository.IntansiUserRepository()
		pasien.Token = token["token"]
		pasien.RefreshToken = token["refresh_token"]

		if pasien.LinkFoto == "" {
			pasien.LinkFoto = "images/default_image.png"
		}

		// Tambahkan data alamat
		alamat, _ := uh.UserRepository.GetAlamatRepository(user.Alamat)

		m["absensi"] = ""
		m["users"] = pasien
		m["instansi"] = instansi
		m["status"] = "Pasien"
		m["alamat"] = alamat

	}

	response := helper.APIResponse("Login berhasil", http.StatusOK, m)
	uh.Logging.Info("Login berhasil")
	c.JSON(http.StatusOK, response)

}

// LAST ABSENSI
func (uh *UserHandler) LastAbsensi(c *gin.Context) {
	userID := c.MustGet("userID").(string)
	riwayat, err := uh.UserRepository.RiwayatAbsenWithLimitRepository(userID)

	if err != nil {
		response := helper.APIResponseFailure("Token tidak boleh kosong", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Success", http.StatusOK, riwayat)
	uh.Logging.Info("Success")
	c.JSON(http.StatusOK, response)
}

// @Summary			Verifikasi OTP
// @Description		Endpoint yand digunakan untuk register pada aplikasi Mobile Admisi
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth			body		dto.RequestOTPVerifikasi		true	"Request OTP Verifikasi"
// @Success			200				{object}  	user.KodeOtp
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/verifikasi-otp 	[post]
func (uh *UserHandler) VerifikasiOTP(c *gin.Context) {
	payload := new(dto.RequestOTPVerifikasi)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		uh.Logging.Info(constant.IsianTidakLengkap)
		response := helper.APIResponseFailure(constant.IsianTidakLengkap.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	verifikasiOTP, err := uh.UserRepository.OTPVerifikasiRepository(*payload)
	if err != nil || len(verifikasiOTP.Nik) == 0 {
		uh.Logging.Error(constant.VerifikasiOtpGagal)
		response := helper.APIResponseFailure(constant.VerifikasiOtpGagal.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	now := time.Now().Unix()
	fmt.Println(verifikasiOTP.Exp)

	if int64(verifikasiOTP.Exp) < int64(now) {
		uh.Logging.Error(constant.UserExpired)
		response := helper.APIResponseFailure(constant.UserExpired.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Verifikasi berhasil", http.StatusOK, verifikasiOTP)
	uh.Logging.Info("Verifikasi berhasil")
	c.JSON(http.StatusOK, response)
}

// @Summary			Create Account
// @Description		Endpoint yand digunakan untuk Membuat Akun pada Aplikasi Mobile Admisi
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth			body		dto.RequestCreateAccount		true	"Request Create Account"
// @Success			200				string  	"Success"
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/create-account 	[post]
func (uh *UserHandler) CreateAccount(c *gin.Context) {
	payload := new(dto.RequestCreateAccount)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		uh.Logging.Info(constant.IsianTidakLengkap)
		response := helper.APIResponseFailure(constant.IsianTidakLengkap.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(payload.NewPassword) < 7 {
		uh.Logging.Error(constant.PasswordLebih8Karakter)
		response := helper.APIResponseFailure(constant.PasswordLebih8Karakter.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// CHECK APAKAH NIK SUDAH ADA
	// CEK APAKAH NIK TERSEBUT SUDAH ADA DI TABLE USER
	userDetail, _ := uh.UserRepository.CariUserByNIKRepository(payload.Nik)
	if userDetail.Nik != "" || len(userDetail.Nik) > 0 {
		uh.Logging.Info(constant.DataSudahTerdaftar)
		response := helper.APIResponseFailure(constant.DataSudahTerdaftar.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// CHECK APAKAH STATUS KARYAWAN, LAKUKAN UPDATE PADA TABLE KARYAWAN
	if payload.UserStatus == "Karyawan" {
		// UPDATE AKUN KARYAWAN
		update, err := uh.UserRepository.UpdateAkunKaryawanRepository(*payload)

		if err != nil {
			uh.Logging.Error(constant.RegistrasiGagal)
			response := helper.APIResponseFailure(constant.RegistrasiGagal.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}
		fmt.Println(update)

		// CREATE AKUN USER
		users, err := uh.UserRepository.RegistrasiUserRepository(*payload)
		if err != nil {
			uh.Logging.Error(constant.RegistrasiGagal)
			response := helper.APIResponseFailure(constant.RegistrasiGagal.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, users)
		uh.Logging.Info("Registrasi berhasil")
		c.JSON(http.StatusOK, response)
		return
	}

	//  CHECK APAKAH STATUS SEBAGAI PASIEN, LAKUKAN UPDATE PADA TABLE PASIEN
	if payload.UserStatus == "Pasien" {
		_, err := uh.UserRepository.UpdateAkunPasienRepository(*payload)
		if err != nil {
			uh.Logging.Error(constant.RegistrasiGagal)
			response := helper.APIResponseFailure(constant.RegistrasiGagal.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		// CREATE AKUN USER
		users, err := uh.UserRepository.RegistrasiUserRepository(*payload)
		if err != nil {
			uh.Logging.Error(constant.RegistrasiGagal)
			response := helper.APIResponseFailure(constant.RegistrasiGagal.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, users)
		uh.Logging.Info("Registrasi berhasil")
		c.JSON(http.StatusOK, response)
		return

	}
}

func (uh *UserHandler) SaveAreaAbsensi(c *gin.Context) {
	payload := new(dto.ReqSaveAreaAbsensi)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		errorss := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errorss}
		uh.Logging.Info(constant.GagalBuatAkun)
		response := helper.APIResponse("Gagal buat akun", http.StatusAccepted, errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	userID := helper.GetUserIDByToken(c)

	// CARI SIAPA DATA USER DARI TABLE USER
	// LAKUKAN UPDATE DATA GEOLOCATION KEMPLOY BY NIK
	userModel, err := uh.UserUseCase.SaveAreaAbsensiUsecase(userID, payload.KodeLokasi)
	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("User berhasil\ndiregistrasi", http.StatusOK, userModel)
	uh.Logging.Info("User berhasil\ndiregistrasi")
	c.JSON(http.StatusOK, response)
}

func (uh *UserHandler) CreateAccountUser(c *gin.Context) {
	payload := new(dto.ReqCreateAccountUser)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		errorss := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errorss}
		uh.Logging.Error(constant.GagalBuatAkun)
		response := helper.APIResponse(constant.GagalBuatAkun.Error(), http.StatusAccepted, errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	// Ambil user id
	userID := helper.GetUserIDByToken(c)
	user, err := uh.UserUseCase.CreateAccountUserUsecase(userID, *payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// KIRIMKAN TOKEN
	token, _ := rest.GenerateUserToken(user.UidUser)
	mapperSendOTP := uh.UserMapperImpl.ToTokenResponse(token["token"], token["refresh_token"])

	response := helper.APIResponse("User berhasil\ndiregistrasi", http.StatusOK, mapperSendOTP)
	uh.Logging.Info("User berhasil\ndiregistrasi")
	c.JSON(http.StatusOK, response)
}

// func (uh *UserHandler) VerifyKodeOtp(c *gin.Context) {
// 	payload := new(dto.ReqVerifyOTP)
// 	err := c.ShouldBindJSON(&payload)

// 	if err != nil {
// 		errorss := helper.FormatValidationError(err)
// 		errorMessage := gin.H{"errors": errorss}
// 		uh.Logging.Info(constant.VerifikasiOTPGagal)
// 		response := helper.APIResponse(constant.VerifikasiOTPGagal.Error(), http.StatusAccepted, errorMessage)
// 		c.JSON(http.StatusAccepted, response)
// 		return
// 	}

// 	userID := helper.GetUserIDByToken(c)
// 	// VERIFIKASI OTP
// 	otpUser, errs := uh.UserRepository.OTPVerifikasiRepository(payload)

// 	if errs != nil || len(otpUser.KodeOtp) == 0 {
// 		uh.Logging.Info(constant.VerifikasiOTPGagal)
// 		response := helper.APIResponseFailure(constant.VerifikasiOTPGagal.Error(), http.StatusCreated)
// 		c.JSON(http.StatusCreated, response)
// 		return
// 	}

// 	// KIRIMKAN TOKEN
// 	token, _ := rest.GenerateUserToken(otpUser.UidOtp)
// 	mapperSendOTP := uh.UserMapperImpl.ToTokenResponse(token["token"], token["refresh_token"])

// 	response := helper.APIResponse("Verifikasi kode OTP\nberhasil", http.StatusOK, mapperSendOTP)
// 	uh.Logging.Info("Verifikasi kode OTP\nberhasil")
// 	c.JSON(http.StatusOK, response)
// }

func (uh *UserHandler) ResendKodeOTP(c *gin.Context) {
	userID := c.MustGet("userID")
	var decodedByte, _ = base64.StdEncoding.DecodeString(userID.(string))
	var decodedString = string(decodedByte)

	// CARI DATA PADA TABEL OTP
	user, err := uh.UserRepository.FindOTPByIDRepository(decodedString)
	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// KIRIMKAN
	users, err := uh.UserUseCase.ResendKodeOTPUsecase(user.Email, decodedString, user.Nik)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	token, _ := rest.GenerateUserToken(users.UidOtp)
	mapperSendOTP := uh.UserMapperImpl.ToTokenUserResponse(users, token["token"], token["refresh_token"])

	message := fmt.Sprintf("Kode OTP berhasil dikirimkan ke %s", user.Email)
	response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
	uh.Logging.Info(message)
	c.JSON(http.StatusOK, response)
}

// VERIFIKASI DATA
// KIRIMKAN KODE OTP JIKA VERIFIKASI DATA VALID
func (uh *UserHandler) VerifikasiData(c *gin.Context) {
	payload := new(dto.ReqVerifikasiData)
	err := c.ShouldBindJSON(&payload)

	// Tampilkan error validation
	if err != nil {
		uh.Logging.Error(err.Error())
		errorss := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errorss}
		uh.Logging.Error(err.Error())
		response := helper.APIResponse("error", http.StatusAccepted, errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	// CEK APAKAH NIK TERSEBUT SUDAH TERDAFTAR DI APLIKASI MOBILE ABSENSI
	opt, errs := uh.UserUseCase.VerifikasiDataUsecase(payload.Nik, payload.Email)
	if errs != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	token, _ := rest.GenerateUserToken(opt.UidOtp)
	mapperSendOTP := uh.UserMapperImpl.ToTokenUserResponse(opt, token["token"], token["refresh_token"])

	message := fmt.Sprintf("Kode OTP berhasil dikirimkan ke %s", payload.Email)
	response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
	uh.Logging.Info(message)
	c.JSON(http.StatusOK, response)

}

// @Summary			Send OTP
// @Description		Endpoint yand digunakan untuk mengirimkan kode OTP ke user
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth			body		dto.RequestRegiterUser		true	"Request Regitester User"
// @Success			200				{object}  	user.KodeOtp
// @Failure      	201  			string  	 "Silahkan datang kerumah sakit untuk membuat nomor rekam medik"
// @Router			/send-otp 	[post]
func (uh *UserHandler) SendOTP(c *gin.Context) {
	payload := new(dto.RequestRegiterUser)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		uh.Logging.Error(constant.IsianTidakLengkap)
		response := helper.APIResponseFailure(constant.IsianTidakLengkap.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// DI MOBILE APP, MELAKUKAN VALIDASI APAKAH NIK VALID KE SERVER BPJS

	// CEK APAKAH NIK TERSEBUT SUDAH ADA DI TABLE USER
	userDetail, _ := uh.UserRepository.CariUserByNIKRepository(payload.Nik)

	if userDetail.Nik != "" || len(userDetail.Nik) > 0 {
		message := fmt.Sprintf("Data Anda sebelumnya sudah terdaftar sebagai pengguna Mobile %s. Silahkan login", os.Getenv("CONFIG_NAME_APP"))
		uh.Logging.Info(message)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// CEK APAKAH NIK TERDAFTAR DI TABLE EMPLOYE, JIKA ADA, STATUS SEBAGAI KARYAWAN
	cekKaryawan, _ := uh.UserRepository.SearchEmployeRepository(payload.Nik)
	cekPasien, _ := uh.UserRepository.SearchPasienRepository(payload.Nik)

	// JIKA TIDAK ADA DI EMPLOYE DAN DI DPROFILE PASIEN,
	// TAMPILKAN PESAN "Silahkan Datang Kerumah Sakit Untuk Membuat Nomor Rekam Medik"

	if len(cekKaryawan.Ktp) == 0 && len(cekPasien.Nik) == 0 {
		response := helper.APIResponseFailure("Silahkan datang kerumah sakit untuk membuat nomor rekam medik", http.StatusCreated)
		uh.Logging.Info("Silahkan datang kerumah sakit untuk membuat nomor rekam medik")
		c.JSON(http.StatusCreated, response)
		return
	}

	// JIKA NIK ADA DI EMPLOYE DAN DRPROFILE PASIEN, STATUS KARYAWAN
	if len(cekKaryawan.Ktp) > 0 && len(cekPasien.Nik) > 0 {
		// SIMPAN USER SEBAGAI STATUS KARYAWAN
		// REGISTER USER SEBAGAI KARYAWAN,
		// KIRIMKAN OTP
		// CEK APAKAH EMAIL SUDAH PERNAH DI GUNAKAN

		if len(payload.Email) > 0 {
			if cekKaryawan.Email == payload.Email {
				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					uh.Logging.Error(err.Error())
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}
				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, payload.Nohp)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return
			} else {

				isAvailable := uh.UserRepository.FindKarywanByEmailRepository(payload.Email)
				if isAvailable {
					msg := "Email tersebut sudah terdaftar"
					uh.Logging.Error(msg)
					response := helper.APIResponseFailure(msg, http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, payload.Nohp)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return
			}
		}

		if len(payload.Nohp) > 0 {
			reqHP := payload.Nohp[2:len(payload.Nohp)]
			newHP := "0" + reqHP

			if newHP == cekKaryawan.Hp {
				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}
				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, newHP)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return
			} else {
				isAvailable := uh.UserRepository.FindKarywanByNoHPRepository(newHP)
				fmt.Println("CEK KARYAWAB BY NO HP")
				fmt.Println(isAvailable)
				if isAvailable {
					response := helper.APIResponseFailure("Nomor HP tersebut sudah terdaftar", http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, newHP)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return

			}

		}

	}

	// JIKA STATUS SEBAGAI KARYAWAN
	if len(cekKaryawan.Ktp) > 0 {
		// SIMPAN USER SEBAGAI STATUS KARYAWAN
		// CEK APAKAH EMAIL BERISI
		if len(payload.Email) > 0 {
			if cekKaryawan.Email == payload.Email {
				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}
				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, payload.Nohp)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return
			} else {
				isAvailable := uh.UserRepository.FindKarywanByEmailRepository(payload.Email)
				if isAvailable {
					response := helper.APIResponseFailure(constant.EmailTersebutSudahTerdaftar.Error(), http.StatusCreated)
					uh.Logging.Info(constant.EmailTersebutSudahTerdaftar)
					c.JSON(http.StatusCreated, response)
					return
				}

				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, payload.Nohp)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return
			}
		}

		// CEK APAKAH NOMOR HP BERISI
		if len(payload.Nohp) > 0 {
			reqHP := payload.Nohp[2:len(payload.Nohp)]
			newHP := "0" + reqHP

			if newHP == cekKaryawan.Hp {
				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}
				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, payload.Nohp)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return
			} else {
				isAvailable := uh.UserRepository.FindKarywanByNoHPRepository(newHP)
				fmt.Println("CEK KARYAWAB BY NO HP")
				fmt.Println(isAvailable)
				if isAvailable {
					response := helper.APIResponseFailure(constant.NomorHPSudahTerdaftar.Error(), http.StatusCreated)
					uh.Logging.Error(constant.NomorHPSudahTerdaftar)
					c.JSON(http.StatusCreated, response)
					return
				}

				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, newHP)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return

			}

		}
	}

	// CEK APAKAH NIK TERDAFTAR DI DPROFILE PASIEN, JIKA ADA, STATUS SEBAGAI PASIEN
	if len(cekPasien.Nik) > 0 {
		// SIMPAN USER SEBAGAI STATUS PASIEN
		// KIRIMKAN STATUS SEBAGAI PASIEN
		if len(payload.Email) > 0 {
			if cekKaryawan.Email == payload.Email {
				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Pasien")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}
				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Pasien", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, payload.Nohp)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return
			} else {

				isAvailable := uh.UserRepository.FindPasienByEmailRepository(payload.Email)
				if isAvailable {
					response := helper.APIResponseFailure(constant.EmailTersebutSudahTerdaftar.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Pasien")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Pasien", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, payload.Nohp)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return

			}
		}

		// CEK APAKAH NOMOR HP BERISI
		if len(payload.Nohp) > 0 {
			reqHP := payload.Nohp[2:len(payload.Nohp)]
			newHP := "0" + reqHP

			if newHP == cekPasien.Hp {
				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
				if err != nil {
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}
				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Karyawan", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, payload.Nohp)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return
			} else {
				isAvailable := uh.UserRepository.FindPasienByNoHPRepository(newHP)
				if isAvailable {
					response := helper.APIResponseFailure(constant.NomorHPSudahTerdaftar.Error(), http.StatusCreated)
					uh.Logging.Info(constant.NomorHPSudahTerdaftar.Error())
					c.JSON(http.StatusCreated, response)
					return
				}

				sendOTP, err := uh.UserRepository.CreateOPTRepository(*payload, "Pasien")
				if err != nil {
					uh.Logging.Info(err.Error())
					response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
					c.JSON(http.StatusCreated, response)
					return
				}

				mapperSendOTP := uh.UserMapperImpl.ToSendOTP(sendOTP, "Pasien", payload.Email, payload.Nohp)
				message := fmt.Sprintf("Kode OTP Berhasil dikirim ke %s %s", payload.Email, newHP)
				uh.Logging.Info(message)
				response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
				c.JSON(http.StatusOK, response)
				return

			}

		}

	}

	response := helper.APIResponseFailure(constant.SilahkanDatangKerumahSakit.Error(), http.StatusCreated)
	uh.Logging.Info(constant.SilahkanDatangKerumahSakit.Error())
	c.JSON(http.StatusCreated, response)

}

// @Summary			Register
// @Description		Endpoint yand digunakan untuk register pada aplikasi Mobile Admisi
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth			body		dto.RequestRegiterUser		true	"Request Register User"
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/register 	[post]
func (uh *UserHandler) Register(c *gin.Context) {
	payload := new(dto.RequestRegiterUser)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Isian tidak lengkap", http.StatusCreated)
		uh.Logging.Info(response)
		c.JSON(http.StatusCreated, response)
		return
	}

	// DI MOBILE APP, MELAKUKAN VALIDASI APAKAH NIK VALID KE SERVER BPJS

	// CEK APAKAH NIK TERSEBUT SUDAH ADA DI TABLE USER
	userDetail, errs := uh.UserRepository.CariUserByNIKRepository(payload.Nik)

	if errs != nil {
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		uh.Logging.Info(response)
		c.JSON(http.StatusCreated, response)
		return
	}

	if userDetail.Nik != "" || len(userDetail.Nik) > 0 {
		message := fmt.Sprintf("Data Anda sebelumnya sudah terdaftar sebagai pengguna %s. Silahkan login ", os.Getenv("CONFIG_NAME_APP"))
		response := helper.APIResponseFailure(message, http.StatusCreated)
		uh.Logging.Info(response)
		c.JSON(http.StatusCreated, response)
		return
	}

	// CEK APAKAH NIK TERDAFTAR DI TABLE EMPLOYE, JIKA ADA, STATUS SEBAGAI KARYAWAN
	// CEK APAKAH NIK TERDAFTAR DI TABLE EMPLOYE, JIKA ADA, STATUS SEBAGAI PASIEN
	cekKaryawan, _ := uh.UserRepository.SearchEmployeRepository(payload.Nik)
	cekPasien, _ := uh.UserRepository.SearchPasienRepository(payload.Nik)

	// JIKA TIDAK ADA DI EMPLOYE DAN DI DPROFILE PASIEN,
	// TAMPILKAN PESAN "Silahkan Datang Kerumah Sakit Untuk Membuat Nomor Rekam Medik"

	if len(cekKaryawan.Ktp) == 0 && len(cekPasien.Nik) == 0 {
		response := helper.APIResponseFailure("Silahkan datang kerumah sakit untuk membuat nomor rekam medik", http.StatusCreated)
		uh.Logging.Info(response)
		c.JSON(http.StatusCreated, response)
		return
	}

	// JIKA NIK ADA DI EMPLOYE DAN DRPROFILE PASIEN, STATUS KARYAWAN
	if len(cekKaryawan.Ktp) > 0 && len(cekPasien.Nik) > 0 {
		// SIMPAN USER SEBAGAI STATUS KARYAWAN
		// REGISTER USER SEBAGAI KARYAWAN,  KIRIMKAN OTP
		topRes, _ := uh.UserRepository.CreateOPTRepository(*payload, "Karyawan")
		message := fmt.Sprintf("Kode OPT berhasil dikirimkan %s", "")
		response := helper.APIResponse(message, http.StatusOK, topRes)
		uh.Logging.Info(response)
		c.JSON(http.StatusOK, response)
		return
	}

	if len(cekKaryawan.Ktp) > 0 {
		// SIMPAN USER SEBAGAI STATUS KARYAWAN
		karyawan, _ := uh.UserRepository.RegisterKaryawanRepository(*payload)
		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, karyawan)
		uh.Logging.Info(response)
		c.JSON(http.StatusOK, response)
		return
	}

	// CEK APAKAH NIK TERDAFTAR DI DPROFILE PASIEN, JIKA ADA, STATUS SEBAGAI PASIEN
	if len(cekPasien.Nik) > 0 {
		// SIMPAN USER SEBAGAI STATUS PASIEN
		pasien, _ := uh.UserRepository.RegisterPasienRepository(*payload, cekPasien.Id)
		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, pasien)
		uh.Logging.Info(response)
		c.JSON(http.StatusOK, response)
		return
	}

	response := helper.APIResponseFailure("Silahkan datang kerumah sakit untuk membuat nomor rekam medik", http.StatusCreated)
	uh.Logging.Info(response)
	c.JSON(http.StatusCreated, response)
}

// @Summary			Change Alamat User
// @Description		Endpoint yand digunakan untuk mengubah alamt user
// @Tags			Alamat
// @Accept			json
// @Produce			json
// @Param			auth				body		dto.RequestDeleteAlamat		true	"Request Change Alamat"
// @Success			200					{object}  	user.AlamatUser
// @Failure      	201  				{array}  	helper.FailureResponse
// @Router			/change-alamat-user	[post]
func (uh *UserHandler) ChangeAlamatUser(c *gin.Context) {
	payload := new(dto.RequestDeleteAlamat)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	// UPDATE ALAMAT YANG ADA DI TABLE USER
	data, errs := uh.UserRepository.UpdateAlamatSelectedUserRepository(payload.ID, userID)

	if errs != nil {
		msg := "Data gagal diubah"
		uh.Logging.Error(msg)
		response := helper.APIResponseFailure(msg, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
	} else {
		msg := "Data berhasil diubah"
		uh.Logging.Info(msg)
		response := helper.APIResponse(msg, http.StatusOK, data)
		c.JSON(http.StatusOK, response)
	}

}

// @Summary			Delete Alamat User
// @Description		Endpoint yand digunakan untuk menghapus alamat user
// @Tags			Alamat
// @Accept			json
// @Produce			json
// @Param			auth				body		dto.RequestDeleteAlamat		true	"Request Delete Alamat"
// @Success			200					{object}  	[]user.AlamatUser
// @Failure      	201  				{array}  	helper.FailureResponse
// @Router			/alamat-delete		[post]
func (uh *UserHandler) DeleteAlamat(c *gin.Context) {
	payload := new(dto.RequestDeleteAlamat)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// GET DATA USER DARI TABLE USERS
	userID := c.MustGet("userID").(string)
	userDetail, _ := uh.UserRepository.GetUserByIDRepository(userID)

	// Simpan alamat User
	errs := uh.UserRepository.DeleteAlamatUserRepository(*payload)
	if errs != nil {
		msg := "Data gagal disimpan"
		uh.Logging.Error(msg)
		response := helper.APIResponseFailure(msg, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// GET ALAMAT USERS
	detail, _ := uh.UserRepository.AlamatUserRepository(userDetail.Nik)
	if len(detail) == 0 {
		msg := "Data kosong"
		uh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m := map[string]any{}
	m["list"] = detail

	response := helper.APIResponse("Ok", http.StatusOK, m)
	uh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary			Simpan Alamat User
// @Description		Endpoint yand digunakan untuk menyimpan alamat user
// @Tags			Alamat
// @Accept			json
// @Produce			json
// @Param			auth				body		dto.RequestAlamatUser		true	"Request Delete Alamat"
// @Success			200					{object}  	[]user.AlamatUser
// @Failure      	201  				{array}  	helper.FailureResponse
// @Router			/alamat-save		[post]
func (uh *UserHandler) SimpanAlamat(c *gin.Context) {
	payload := new(dto.RequestAlamatUser)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	// GET DATA USER DARI TABLE USERS
	userDetail, _ := uh.UserRepository.GetUserByIDRepository(userID)

	// Simpan alamat User
	errs := uh.UserRepository.SaveAlamatUserRepository(*payload, userDetail.Nik)
	if errs != nil {
		msg := "Data gagal disimpan"
		uh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// GET USERS
	detail, _ := uh.UserRepository.AlamatUserRepository(userDetail.Nik)

	if len(detail) == 0 {
		msg := "Data kosong"
		uh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m := map[string]any{}
	m["list"] = detail

	response := helper.APIResponse("Ok", http.StatusOK, m)
	uh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)

}

// @Summary			Get Data Alamat
// @Description		Get alamat user
// @Tags			Alamat
// @Produce			json
// @Success			200					{object}  	[]user.AlamatUser
// @Failure      	201  				{array}  	helper.FailureResponse
// @Router			/alamat		[get]
func (uh *UserHandler) Alamat(c *gin.Context) {
	userID := c.MustGet("userID").(string)

	// GET DATA USER DARI TABLE USERS
	userDetail, _ := uh.UserRepository.GetUserByIDRepository(userID)

	// GET USERS
	detail, _ := uh.UserRepository.AlamatUserRepository(userDetail.Nik)

	if len(detail) == 0 {
		msg := "Data kosong"
		uh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	m := map[string]any{}
	m["list"] = detail

	response := helper.APIResponse("Ok", http.StatusOK, m)
	uh.Logging.Info("OK")
	c.JSON(http.StatusOK, response)
}

// UPDATE PROFILE
// @Summary			Update Profile User
// @Description		Endpoint yand digunakan untuk update profile user
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth		body		dto.RequestUpdateProfil		true	"Request Update Profile User"
// @Success			200			{object}  	user.Pasien
// @Failure      	201  		{array}  	helper.FailureResponse
// @Router			/update-profile	[post]
func (uh *UserHandler) UpdateUser(c *gin.Context) {
	payload := new(dto.RequestUpdateProfil)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	// GET DATA USER DARI TABLE USERS
	chekUser, _ := uh.UserRepository.GetUserByIDRepository(userID)
	fmt.Println(chekUser)

	if chekUser.Status == "Karyawan" {
		// LAKUKAN UPDATE PADA TABLE KEMPLOYE
		value, err := uh.UserRepository.UpdateKaryawanByNikRepository(chekUser.Nik, *payload)
		if err != nil || value.Ktp == "" {
			uh.Logging.Error(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		// JIKA DATA-NYA ADA
		response := helper.APIResponse("Ok", http.StatusOK, value)
		uh.Logging.Info("OK")
		c.JSON(http.StatusOK, response)
		return
	}

	if chekUser.Status == "Pasien" {

		value, err := uh.UserRepository.UpdatePasienByNikRepository(chekUser.Nik, *payload)

		if err != nil || value.Nik == "" {
			uh.Logging.Error(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		msg := "Data berhasil diubah"
		response := helper.APIResponse(msg, http.StatusOK, value)
		uh.Logging.Info(msg)
		c.JSON(http.StatusOK, response)
		return

	}
}

func (uh *UserHandler) AbsensiKeluar(c *gin.Context) {
	payload := new(dto.RequestAbsensiKeluar)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// AMBIL USER ID DARI TOKEN
	userID := helper.GetUserIDByToken(c)
	fmt.Println(userID)
	newUser, err := uh.UserUseCase.AbsensiKeluarUsecase(payload.JamKeluar, payload.Tanggal, userID)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	data := uh.UserMapperImpl.ToAbsensiResponseMapper(newUser)

	response := helper.APIResponse("Absensi keluar berhasil", http.StatusOK, data)
	c.JSON(http.StatusOK, response)
}

// ABSENSI
// @Summary			Absensi Keluar
// @Description		Endpoint yang digunakan untuk absen masuk
// @Tags			Absensi
// @Accept			json
// @Produce			json
// @Param			absensi-masuk	body		dto.RequestAbsenKeluar		true	"RequestAbsenKeluar"
// @Success			200				{object}  	user.Absensi
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/absen-keluar	[post]
func (uh *UserHandler) AbsenKeluar(c *gin.Context) {
	payload := new(dto.RequestAbsenKeluar)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	// CEK APAKAH ADA ABSENSI MASUK
	check, err := uh.UserRepository.CheckAbsenKeluarRepository(userID, *payload)
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// LAKUKAN VALIDASI TANGGAL
	valid := uh.UserUseCase.ValidasiTanggalUsecase(payload.Tanggal)
	if !valid {
		response := helper.APIResponseFailure("Format Tanggal (YYYY-MM-DD)", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// CHEK JAM MASUK
	if check.JamMasuk == "00:00:00" || check.JamMasuk == "" {
		message := fmt.Sprintf("Anda belum melakukan absen masuk pada tanggal %s", payload.Tanggal)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// VALIDASI USER MELAKUKAN ABSEN PADA JAM PULANG
	// AMBIL DATA USER
	detailUser, _ := uh.UserRepository.GetByIDRepository(userID)
	detailInstansi, _ := uh.UserRepository.IntansiUserRepository()
	pulang, err := uh.UserUseCase.ValidasiJamPulangUsecase(*payload, detailUser, detailInstansi)

	if err != nil || pulang == "" {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if check.JamKeluar != "00:00:00" {
		message := fmt.Sprintf("Anda sudah melakukan absen keluar pada tanggal %s", payload.Tanggal)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	absenKeluar, errs := uh.UserRepository.InsertAbsenKeluarRespository(userID, *payload)

	if errs != nil || absenKeluar.JamKeluar == "" {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	absen, _ := uh.UserRepository.TakeAbsensiRepository(userID, payload.Tanggal)

	response := helper.APIResponse("Absen keluar berhasil", http.StatusOK, absen)
	c.JSON(http.StatusOK, response)

}

// @Summary			Detail Profil Pasien
// @Description		Endpoint yang digunakan untuk mendapatkan data profile pasien
// @Tags			Library
// @Accept			json
// @Produce			json
// @Param			cari-pasien	body			dto.RequestCariPasien		true	"RequestCariPasien"
// @Success			200				{object}  	user.Pasien
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/caripasien	[post]
func (uh *UserHandler) DetailProfilePasien(c *gin.Context) {
	payload := new(dto.RequestCariPasien)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Nik belum diisi", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(payload.Nik) < 15 {
		fmt.Println(len(payload.Nik))
		response := helper.APIResponseFailure("NIK tidak sesuai", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	pasien, err := uh.UserRepository.CariPasienByNIKRepository(payload.Nik)
	if err != nil || pasien.Id == "" {
		message := fmt.Sprintf("Pasien dengan nik %s tidak ditemukan", payload.Nik)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("OK", http.StatusOK, pasien)
	c.JSON(http.StatusOK, response)

}

// ABSENSI MASUK
func (uh *UserHandler) AbsensiMasuk(c *gin.Context) {
	payload := new(dto.RequestAbsensiMasuk)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// AMBIL USER ID DARI TOKEKN
	userID := helper.GetUserIDByToken(c)
	absensi, err := uh.UserUseCase.AbsensiMasukUsecase(payload.JamMasuk, payload.Tanggal, userID)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	data := uh.UserMapperImpl.ToAbsensiResponseMapper(absensi)

	response := helper.APIResponse("Absensi masuk berhasil", http.StatusOK, data)
	c.JSON(http.StatusOK, response)
}

// ABSENSI
// @Summary			Absensi Masuk
// @Description		Endpoint yand digunakan untuk Absensi Masuk User
// @Tags			Absensi
// @Accept			json
// @Produce			json
// @Param			absensi-masuk	body		dto.RequestAbsenMasuk		true	"Request Absensi Masuk User"
// @Success			200				{object}  	user.Absensi
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/absen-masuk	[post]
func (uh *UserHandler) AbsenMasuk(c *gin.Context) {
	payload := new(dto.RequestAbsenMasuk)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// VALIDASI JAM
	reqWaktu := payload.Tanggal + " " + payload.JamMasuk
	jam, err := time.Parse("2006-01-02 15:04:05", reqWaktu)
	fmt.Println(jam)
	if err != nil {
		message := fmt.Sprintf("Format jam 'hh:mm:ss' %s", payload.JamMasuk)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	check, err := uh.UserRepository.GetAbsenByDateRepository(payload.Tanggal)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	valid := uh.UserUseCase.ValidasiTanggalUsecase(payload.Tanggal)
	if !valid {
		response := helper.APIResponseFailure("Format Tanggal (YYYY-MM-DD)", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if check.JamMasuk != "" {
		message := fmt.Sprintf("Anda sudah melakukan absen masuk pada tanggal %s", payload.Tanggal)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	value, err := uh.UserRepository.InsertAbsenMasukRepository(userID, *payload)
	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Absen masuk berhasil", http.StatusOK, value)
	c.JSON(http.StatusOK, response)
}

// LUPA PASSWORD
// @Summary			Lupa Password
// @Description		Endpoint yand digunakan untuk user yang lupa password
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth			body		dto.RequestLupaPassword		true	"Request Lupa Password"
// @Success			200				{object}  	helper.Response
// @Failure      	201  			{array}  	helper.FailureResponse
// @Router			/lupa-password 	[post]
func (uh *UserHandler) LupaPassword(c *gin.Context) {
	payload := new(dto.RequestLupaPassword)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// CARI DATA PENGGUNA BERDASARKAN NIK,
	detailUser, err := uh.UserRepository.CariUserByNIKRepository(payload.Nik)

	if err != nil || detailUser.Nik == "" {
		message := fmt.Sprintf("User dengan nik %s, belum terdaftar", payload.Nik)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// JIKA DATA USER TIDAK AKTIF
	if detailUser.IsActive == "N" {
		message := fmt.Sprintf("User dengan nik %s, tidak aktif. Silahkan hubungi administrator", payload.Nik)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// PASTIKAN EMAIL SESUAI DENGAN DENGAN PEMILIK AKUN
	if detailUser.Status == "Pasien" {
		detailPasien, _ := uh.UserRepository.CariPasienByNIKRepository(payload.Nik)

		if detailPasien.Email != payload.Email {
			response := helper.APIResponseFailure("Data anda tidak sesuai dengan email tersebut", http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		// KIRIMKAN OTP KE EMAIL TERSEBUT
		resOPT, err := uh.UserRepository.SendOtpToEmailRepository(payload.Nik, payload.Email)
		if err != nil {
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		response := helper.APIResponse("Kode OTP berhasil dikirimkan", http.StatusOK, resOPT)
		c.JSON(http.StatusOK, response)

	}

	if detailUser.Status == "Karyawan" {
		detailKaryawan, _ := uh.UserRepository.CariKaryawanByNIKRepository(payload.Nik)
		if detailKaryawan.Email != payload.Email {
			response := helper.APIResponseFailure("Data anda tidak sesuai dengan email tersebut", http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		// KIRIMKAN OTP KE EMAIL TERSEBUT
		resOPT, err := uh.UserRepository.SendOtpToEmailRepository(payload.Nik, payload.Email)
		if err != nil {
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		response := helper.APIResponse("Kode OTP berhasil dikirimkan", http.StatusOK, resOPT)
		c.JSON(http.StatusOK, response)
	}

}

func (uh *UserHandler) SignInNiWithDeviceUser(c *gin.Context) {
	payload := new(dto.RequestLoginWithDevices)
	err := c.ShouldBindJSON(&payload)

	if err != nil {
		errorss := helper.FormatValidationError(err)
		errorMessage := gin.H{"errors": errorss}
		uh.Logging.Error(err.Error())
		response := helper.APIResponse("Gagal login", http.StatusAccepted, errorMessage)
		c.JSON(http.StatusAccepted, response)
		return
	}

	user, err := uh.UserUseCase.SignInNiWithDeviceUserUsecase(payload.Nik, payload.Password, payload.TokenDevices)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Login berhasil", http.StatusOK, user)
	c.JSON(http.StatusOK, response)

}

// @Summary			Sign In By NIK And ID Devices
// @Description		Endpoint yand digunakan untuk user Login dengan NIK Serta mengirimkan ID Device Smartphone
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth		body		dto.RequesLoginByNIKtHeader		true	"Request Login By NIK In Headear"
// @Success			200			{object}  	helper.Response
// @Failure      	201  		{array}  	helper.FailureResponse
// @Router			/v2/sign-in	[get]
func (uh *UserHandler) SignInByNikWithDevices(c *gin.Context) {
	payload := new(dto.RequesLoginWithDevices)
	err := c.ShouldBindHeader(&payload)

	if err != nil {
		uh.Logging.Error("NIK atau Password Tidak Sesuai")
		response := helper.APIResponseFailure("NIK atau Password Tidak Sesuai", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// VALIDASI BY NIK
	// JIKA NIK TIDAK DITEMUKAN DI TABLE USER,
	// User dengan nik tersebut belum terdaftar.
	chekUser, err := uh.UserRepository.CariUserByNIKRepository(payload.Nik)

	if err != nil || chekUser.Nik == "" {
		message := fmt.Sprintf("User dengan nik %s, belum terdaftar", payload.Nik)
		uh.Logging.Info(message)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// VERIFIKASI HASH PASSWORD
	err = bcrypt.CompareHashAndPassword([]byte(chekUser.Password), []byte(payload.Password))
	if err != nil {
		uh.Logging.Error("Password salah")
		response := helper.APIResponseFailure("Password salah", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if chekUser.IsActive == "N" {
		response := helper.APIResponseFailure("Akun tersebut tidak aktif", http.StatusCreated)
		uh.Logging.Info("Akun tersebut tidak aktif")
		c.JSON(http.StatusCreated, response)
		return
	}

	// JIKA NIK DITEMUKAN, CHECK STATUS
	// JIKA STATUS KARYAWAN, JOIN NIK KE kemploye

	// SIMPAN DATA DEVICES, JIKA ID DEVICE, NAMA DEVICES, TOKEN DEVICE DI ISI
	if len(payload.IDDevice) > 0 || len(payload.NamaDevice) > 0 || len(payload.TokenDevice) > 0 {
		// SIMPAN DATA DEVICES
		dev, err := uh.UserRepository.SaveDeviceUserRepository(*payload, string(rune(chekUser.IdUser)))
		if err != nil {
			fmt.Println(err.Error())
		}
		fmt.Print(dev)
	}

	m := map[string]any{}
	if chekUser.Status == "Karyawan" {
		// AMBIL DATA DARI TABLE KEMPLOYE
		karyawan, _ := uh.UserRepository.CariKaryawanByNIKRepository(chekUser.Nik)

		// Generate TOKEN
		// CHECK SHIFT USER HARI INI
		shiftUser, _ := uh.UserRepository.GetShiftByNIKRepository(payload.Nik)

		token, _ := rest.GenerateTokenUser(chekUser)
		instansi, _ := uh.UserRepository.IntansiUserRepository()
		karyawan.Token = token["token"]
		karyawan.Shift = shiftUser.Sift
		karyawan.RefreshToken = token["refresh_token"]

		if karyawan.Filephoto == "" {
			karyawan.Filephoto = "images/default_image.png"
		}

		// Tambahkan data alamat
		alamat, _ := uh.UserRepository.GetAlamatRepository(chekUser.Alamat)

		m["status"] = "Karyawan"
		m["users"] = karyawan
		m["instansi"] = instansi
		m["alamat"] = alamat

	}

	if chekUser.Status == "Pasien" {
		pasien, _ := uh.UserRepository.CariPasienByNIKRepository(chekUser.Nik)

		token, _ := rest.GenerateTokenUser(chekUser)
		instansi, _ := uh.UserRepository.IntansiUserRepository()
		pasien.Token = token["token"]
		pasien.RefreshToken = token["refresh_token"]
		if pasien.LinkFoto == "" {
			pasien.LinkFoto = "images/default_image.png"
		}

		// Tambahkan data alamat
		alamat, _ := uh.UserRepository.GetAlamatRepository(chekUser.Alamat)

		m["users"] = pasien
		m["instansi"] = instansi
		m["status"] = "Pasien"
		m["alamat"] = alamat
	}

	// JIKA STATUS PASIEN, JOIN NIK KE dprofilePasien
	response := helper.APIResponse("Login berhasil", http.StatusOK, m)
	c.JSON(http.StatusOK, response)

}

// SIGN IN
// @Summary			Sign In By NIK
// @Description		Endpoint yand digunakan untuk user Login dengan NIK
// @Tags			Auth
// @Accept			json
// @Produce			json
// @Param			auth		body		dto.RequesLoginByNIKtHeader		true	"Request Login By NIK In Headear"
// @Success			200			{object}  	helper.Response
// @Failure      	201  		{array}  	helper.FailureResponse
// @Router			/sign-in	[get]
func (uh *UserHandler) SignInByNik(c *gin.Context) {

	payload := new(dto.RequesLoginByNIKtHeader)
	err := c.ShouldBindHeader(&payload)

	if err != nil {
		response := helper.APIResponseFailure("NIK atau Password Tidak Sesuai", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// VALIDASI BY NIK
	// JIKA NIK TIDAK DITEMUKAN DI TABLE USER,
	// User dengan nik tersebut belum terdaftar.
	chekUser, err := uh.UserRepository.CariUserByNIKRepository(payload.Nik)

	if err != nil || chekUser.Nik == "" {
		message := fmt.Sprintf("User dengan nik %s, belum terdaftar", payload.Nik)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// VERIFIKASI HASH PASSWORD
	err = bcrypt.CompareHashAndPassword([]byte(chekUser.Password), []byte(payload.Password))
	if err != nil {
		response := helper.APIResponseFailure("Password salah", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if chekUser.IsActive == "N" {
		response := helper.APIResponseFailure("Akun tersebut tidak aktif", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// JIKA NIK DITEMUKAN, CHECK STATUS
	// JIKA STATUS KARYAWAN, JOIN NIK KE kemploye
	m := map[string]any{}

	if chekUser.Status == "Karyawan" {
		// AMBIL DATA DARI TABLE KEMPLOYE
		karyawan, _ := uh.UserRepository.CariKaryawanByNIKRepository(chekUser.Nik)

		// Generate TOKEN
		// CHECK SHIFT USER HARI INI
		shiftUser, _ := uh.UserRepository.GetShiftByNIKRepository(payload.Nik)

		token, _ := rest.GenerateTokenUser(chekUser)
		instansi, _ := uh.UserRepository.IntansiUserRepository()
		karyawan.Token = token["token"]
		karyawan.Shift = shiftUser.Sift
		karyawan.RefreshToken = token["refresh_token"]
		if karyawan.Filephoto == "" {
			karyawan.Filephoto = "images/default_image.png"
		}

		// Tambahkan data alamat
		alamat, _ := uh.UserRepository.GetAlamatRepository(chekUser.Alamat)

		m["status"] = "Karyawan"
		m["users"] = karyawan
		m["instansi"] = instansi
		m["alamat"] = alamat

	}

	if chekUser.Status == "Pasien" {
		pasien, _ := uh.UserRepository.CariPasienByNIKRepository(chekUser.Nik)
		token, _ := rest.GenerateTokenUser(chekUser)
		instansi, _ := uh.UserRepository.IntansiUserRepository()
		pasien.Token = token["token"]
		pasien.RefreshToken = token["refresh_token"]

		if pasien.LinkFoto == "" {
			pasien.LinkFoto = "images/default_image.png"
		}

		// Tambahkan data alamat
		alamat, _ := uh.UserRepository.GetAlamatRepository(chekUser.Alamat)

		m["users"] = pasien
		m["instansi"] = instansi
		m["status"] = "Pasien"
		m["alamat"] = alamat
	}

	// JIKA STATUS PASIEN, JOIN NIK KE dprofilePasien
	response := helper.APIResponse("Login berhasil", http.StatusOK, m)
	c.JSON(http.StatusOK, response)
}

// UPLOAD IMAGES USERS
// @Summary			Upload Photo User
// @Description		Endpoint yand digunakan untuk mengubah photo user
// @Accept			multipart/form-data
// @Tags			Auth
// @Produce			json
// @Param			file		formData		file		true	"Form File"
// @Success			200			{string}  	"urlImage"
// @Failure      	201  		{array}  	helper.FailureResponse
// @Failure      	500  		{array}  	helper.FailureResponse
// @Router			/avatar		[post]
func (uh *UserHandler) UploadAvatar(c *gin.Context) {
	file, err := c.FormFile("avatar")
	if err != nil {
		response := helper.APIResponseFailure("Failed to upload avatar image", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	userID := c.MustGet("userID").(string)

	user, _ := uh.UserRepository.GetUserByIDRepository(userID)

	// DAPATKAN PHOTO SEBELUMNYA, DAN HAPUS
	if user.Status == "Karyawan" {
		kempolye, _ := uh.UserRepository.SearchEmployeRepository(user.Nik)
		os.Remove(kempolye.Filephoto)
	}

	if user.Status == "Pasien" {
		pasien, _ := uh.UserRepository.CariPasienByNIKRepository(user.Nik)
		os.Remove(pasien.LinkFoto)
	}

	// TEMPAT PENYIMPANAN GAMBAR
	path := fmt.Sprintf("images/%d-%s", userID, file.Filename)

	err = c.SaveUploadedFile(file, path)

	if err != nil {
		response := helper.APIResponseFailure("Photo gagal diupload", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	// UPDATE LINK PROFILE
	errs := uh.UserUseCase.UpdatePhotoUserUsecase(user, path)
	if errs != nil {
		// data := gin.H{"is_uploaded": false}
		response := helper.APIResponseFailure("Photo gagal diupload", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	data := gin.H{"urlImage": path}
	response := helper.APIResponse("Photo berhasil diupload", http.StatusOK, data)
	c.JSON(http.StatusOK, response)
}
