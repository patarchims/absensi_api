package handler

import (
	"absensi_api/app/rest"
	"absensi_api/modules/user/dto"
	"absensi_api/pkg/constant"
	"absensi_api/pkg/helper"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

/*
ABSENSI MASUK
*/
func (uh *UserHandler) AbsensiMasukFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestAbsensiMasuk)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// AMBIL USER ID DARI TOKEKN
	userID := helper.GetUserIDByTokenFiber(c)
	absensi, err := uh.UserUseCase.AbsensiMasukUsecase(payload.JamMasuk, payload.Tanggal, userID)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.JSON(response)
	}

	data := uh.UserMapperImpl.ToAbsensiResponseMapper(absensi)

	response := helper.APIResponse("Absensi masuk berhasil", http.StatusOK, data)
	return c.JSON(response)
}

func (uh *UserHandler) SignInNiWithDeviceUserFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestLoginWithDevicesV2)
	errs := c.BodyParser(&payload)

	uh.Logging.Info(payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	user, err := uh.UserUseCase.SignInNiWithDeviceUserUsecase(payload.Nik, payload.Password, payload.TokenDevices)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	response := helper.APIResponse("Login berhasil", http.StatusOK, user)
	return c.Status(fiber.StatusOK).JSON(response)

}

func (uh *UserHandler) SignInByNikWithDevicesFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequesLoginWithDevices)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// VALIDASI BY NIK
	// JIKA NIK TIDAK DITEMUKAN DI TABLE USER,
	// User dengan nik tersebut belum terdaftar.
	chekUser, err := uh.UserRepository.CariUserByNIKRepository(payload.Nik)

	if err != nil || chekUser.Nik == "" {
		message := fmt.Sprintf("User dengan nik %s, belum terdaftar", payload.Nik)
		uh.Logging.Info(message)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)

	}

	// VERIFIKASI HASH PASSWORD
	err = bcrypt.CompareHashAndPassword([]byte(chekUser.Password), []byte(payload.Password))
	if err != nil {
		uh.Logging.Error("Password salah")
		response := helper.APIResponseFailure("Password salah", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if chekUser.IsActive == "N" {
		response := helper.APIResponseFailure("Akun tersebut tidak aktif", http.StatusCreated)
		uh.Logging.Info("Akun tersebut tidak aktif")
		return c.Status(fiber.StatusAccepted).JSON(response)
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
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) UserSessionFiberHandler(c *fiber.Ctx) error {
	// GET USER ID DARI TOKEN
	userID := helper.GetUserIDByTokenFiber(c)
	user, err := uh.UserUseCase.UserSersionUsecase(userID)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)

	}

	response := helper.APIResponse("Ok", http.StatusOK, user)
	uh.Logging.Info(response)
	return c.Status(fiber.StatusOK).JSON(response)
}

// LAST ABSENSI
func (uh *UserHandler) LastAbsensiFiberHandler(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	riwayat, err := uh.UserRepository.RiwayatAbsenWithLimitRepository(userID)

	if err != nil {
		response := helper.APIResponseFailure("Token tidak boleh kosong", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	response := helper.APIResponse("Success", http.StatusOK, riwayat)
	uh.Logging.Info("Success")
	return c.Status(fiber.StatusOK).JSON(response)
}

// ABSENSI KELUAR
func (uh *UserHandler) AbsensiKeluarFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestAbsensiKeluarV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// AMBIL USER ID DARI TOKEN
	userID := helper.GetUserIDByTokenFiber(c)
	fmt.Println(userID)
	newUser, err := uh.UserUseCase.AbsensiKeluarUsecase(payload.JamKeluar, payload.Tanggal, userID)

	if err != nil {
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(response)
	}

	data := uh.UserMapperImpl.ToAbsensiResponseMapper(newUser)

	response := helper.APIResponse("Absensi keluar berhasil", http.StatusOK, data)
	return c.JSON(response)
}

func (uh *UserHandler) SaveAreaAbsensiFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.ReqSaveAreaAbsensiV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	userID := helper.GetUserIDByTokenFiber(c)

	// CARI SIAPA DATA USER DARI TABLE USER
	// LAKUKAN UPDATE DATA GEOLOCATION KEMPLOY BY NIK
	userModel, err := uh.UserUseCase.SaveAreaAbsensiUsecase(userID, payload.KodeLokasi)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	response := helper.APIResponse("User berhasil\ndiregistrasi", http.StatusOK, userModel)
	uh.Logging.Info("User berhasil\ndiregistrasi")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) VerifikasiDataFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.ReqVerifikasiDataV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// CEK APAKAH NIK TERSEBUT SUDAH TERDAFTAR DI APLIKASI MOBILE ABSENSI
	opt, errs := uh.UserUseCase.VerifikasiDataUsecase(payload.Nik, payload.Email)

	if errs != nil {
		uh.Logging.Error(errs.Error())
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	token, _ := rest.GenerateUserToken(opt.UidOtp)
	mapperSendOTP := uh.UserMapperImpl.ToTokenUserResponse(opt, token["token"], token["refresh_token"])

	message := fmt.Sprintf("Kode OTP berhasil dikirimkan ke %s", payload.Email)
	response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
	uh.Logging.Info(message)
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) ResendKodeOTPFiberHandler(c *fiber.Ctx) error {
	userID := helper.GetUserIDByTokenFiber(c)
	// CARI DATA PADA TABEL OTP
	user, err := uh.UserRepository.FindOTPByIDRepository(userID)
	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// KIRIMKAN
	users, err := uh.UserUseCase.ResendKodeOTPUsecase(user.Email, userID, user.Nik)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	token, _ := rest.GenerateUserToken(users.UidOtp)
	mapperSendOTP := uh.UserMapperImpl.ToTokenUserResponse(users, token["token"], token["refresh_token"])

	message := fmt.Sprintf("Kode OTP berhasil dikirimkan ke %s", user.Email)
	response := helper.APIResponse(message, http.StatusOK, mapperSendOTP)
	uh.Logging.Info(message)
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) VerifyKodeOtpFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.ReqVerifyOTPV2)
	errs := c.BodyParser(&payload)

	uh.Logging.Info(payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if err1 := validate.Struct(payload); err1 != nil {
		errors := helper.FormatValidationError(err1)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	userID := helper.GetUserIDByTokenFiber(c)

	// VERIFIKASI OTP
	otpUser, errs1 := uh.UserRepository.OTPVerifyRepository(payload.KodeOTP, userID)

	if errs1 != nil || len(otpUser.KodeOtp) == 0 {
		uh.Logging.Info(constant.VerifikasiOTPGagal)
		response := helper.APIResponseFailure(constant.VerifikasiOTPGagal.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// KIRIMKAN TOKEN
	token, _ := rest.GenerateUserToken(otpUser.UidOtp)
	mapperSendOTP := uh.UserMapperImpl.ToTokenResponse(token["token"], token["refresh_token"])

	response := helper.APIResponse("Verifikasi kode OTP\nberhasil", http.StatusOK, mapperSendOTP)
	uh.Logging.Info("Verifikasi kode OTP\nberhasil")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) LupaPasswordFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestLupaPasswordV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// CARI DATA PENGGUNA BERDASARKAN NIK,
	detailUser, err := uh.UserRepository.CariUserByNIKRepository(payload.Nik)

	if err != nil || detailUser.Nik == "" {
		message := fmt.Sprintf("User dengan nik %s, belum terdaftar", payload.Nik)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		return c.JSON(response)
	}

	// JIKA DATA USER TIDAK AKTIF
	if detailUser.IsActive == "N" {
		message := fmt.Sprintf("User dengan nik %s, tidak aktif. Silahkan hubungi administrator", payload.Nik)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		return c.JSON(response)
	}

	// PASTIKAN EMAIL SESUAI DENGAN DENGAN PEMILIK AKUN
	if detailUser.Status == "Pasien" {
		detailPasien, _ := uh.UserRepository.CariPasienByNIKRepository(payload.Nik)

		if detailPasien.Email != payload.Email {
			response := helper.APIResponseFailure("Data anda tidak sesuai dengan email tersebut", http.StatusCreated)
			return c.JSON(response)
		}

		// KIRIMKAN OTP KE EMAIL TERSEBUT
		resOPT, err := uh.UserRepository.SendOtpToEmailRepository(payload.Nik, payload.Email)
		if err != nil {
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			return c.JSON(response)
		}

		response := helper.APIResponse("Kode OTP berhasil dikirimkan", http.StatusOK, resOPT)
		return c.JSON(response)

	}

	if detailUser.Status == "Karyawan" {
		detailKaryawan, _ := uh.UserRepository.CariKaryawanByNIKRepository(payload.Nik)
		if detailKaryawan.Email != payload.Email {
			response := helper.APIResponseFailure("Data anda tidak sesuai dengan email tersebut", http.StatusCreated)
			return c.JSON(response)
		}

		// KIRIMKAN OTP KE EMAIL TERSEBUT
		resOPT, err := uh.UserRepository.SendOtpToEmailRepository(payload.Nik, payload.Email)
		if err != nil {
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			return c.JSON(response)
		}

		response := helper.APIResponse("Kode OTP berhasil dikirimkan", http.StatusOK, resOPT)
		return c.JSON(response)
	}

	response := helper.APIResponse("Kode OTP berhasil dikirimkan", http.StatusOK, "resOPT")
	return c.JSON(response)
}

func (uh *UserHandler) CreateAccountUserFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.ReqCreateAccountUserV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// Ambil user id
	userID := helper.GetUserIDByTokenFiber(c)
	user, err := uh.UserUseCase.CreateAccountUserUsecaseV2(userID, *payload)

	if err != nil {
		logrus.Error(err)
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// KIRIMKAN TOKEN
	token, _ := rest.GenerateUserToken(user.UidUser)
	mapperSendOTP := uh.UserMapperImpl.ToTokenResponse(token["token"], token["refresh_token"])

	response := helper.APIResponse("User berhasil\ndiregistrasi", http.StatusOK, mapperSendOTP)
	uh.Logging.Info("User berhasil\ndiregistrasi")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) UploadAvatarFiberHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("avatar")
	if err != nil {
		response := helper.APIResponseFailure("Failed to upload avatar image", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	userID := helper.GetUserIDByTokenFiber(c)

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

	err = c.SaveFile(file, path)

	if err != nil {
		response := helper.APIResponseFailure("Photo gagal diupload", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// UPDATE LINK PROFILE
	errs := uh.UserUseCase.UpdatePhotoUserUsecase(user, path)
	if errs != nil {
		// data := gin.H{"is_uploaded": false}
		response := helper.APIResponseFailure("Photo gagal diupload", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	data := gin.H{"urlImage": path}
	response := helper.APIResponse("Photo berhasil diupload", http.StatusOK, data)
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) RegisterFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestRegiterUserV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// DI MOBILE APP, MELAKUKAN VALIDASI APAKAH NIK VALID KE SERVER BPJS

	// CEK APAKAH NIK TERSEBUT SUDAH ADA DI TABLE USER
	userDetail, errs := uh.UserRepository.CariUserByNIKRepository(payload.Nik)

	if errs != nil {
		response := helper.APIResponseFailure(errs.Error(), http.StatusCreated)
		uh.Logging.Info(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if userDetail.Nik != "" || len(userDetail.Nik) > 0 {
		response := helper.APIResponseFailure("Data Anda sebelumnya sudah terdaftar sebagai pengguna Mobile RS Fatima Ketapang. Silahkan login", http.StatusCreated)
		uh.Logging.Info(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// CEK APAKAH NIK TERDAFTAR DI TABLE EMPLOYE, JIKA ADA, STATUS SEBAGAI KARYAWAN
	cekKaryawan, _ := uh.UserRepository.SearchEmployeRepository(payload.Nik)
	// CEK APAKAH NIK TERDAFTAR DI TABLE EMPLOYE, JIKA ADA, STATUS SEBAGAI PASIEN
	cekPasien, _ := uh.UserRepository.SearchPasienRepository(payload.Nik)

	// JIKA TIDAK ADA DI EMPLOYE DAN DI DPROFILE PASIEN,
	// TAMPILKAN PESAN "Silahkan Datang Kerumah Sakit Untuk Membuat Nomor Rekam Medik"

	if len(cekKaryawan.Ktp) == 0 && len(cekPasien.Nik) == 0 {
		response := helper.APIResponseFailure("Silahkan datang kerumah sakit untuk membuat nomor rekam medik", http.StatusCreated)
		uh.Logging.Info(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// JIKA NIK ADA DI EMPLOYE DAN DRPROFILE PASIEN, STATUS KARYAWAN
	if len(cekKaryawan.Ktp) > 0 && len(cekPasien.Nik) > 0 {
		// SIMPAN USER SEBAGAI STATUS KARYAWAN
		// REGISTER USER SEBAGAI KARYAWAN,  KIRIMKAN OTP
		topRes, _ := uh.UserRepository.CreateOPTRepositoryV2(*payload, "Karyawan")
		message := fmt.Sprintf("Kode OPT berhasil dikirimkan %s", "")
		response := helper.APIResponse(message, http.StatusOK, topRes)
		uh.Logging.Info(response)
		return c.Status(fiber.StatusOK).JSON(response)
	}

	if len(cekKaryawan.Ktp) > 0 {
		// SIMPAN USER SEBAGAI STATUS KARYAWAN
		karyawan, _ := uh.UserRepository.RegisterKaryawanRepositoryV2(*payload)
		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, karyawan)
		uh.Logging.Info(response)
		return c.Status(fiber.StatusOK).JSON(response)
	}

	// CEK APAKAH NIK TERDAFTAR DI DPROFILE PASIEN, JIKA ADA, STATUS SEBAGAI PASIEN
	if len(cekPasien.Nik) > 0 {
		// SIMPAN USER SEBAGAI STATUS PASIEN
		pasien, _ := uh.UserRepository.RegisterPasienRepositoryV2(*payload, cekPasien.Id)
		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, pasien)
		uh.Logging.Info(response)
		return c.Status(fiber.StatusOK).JSON(response)
	}

	response := helper.APIResponseFailure("Silahkan datang kerumah sakit untuk membuat nomor rekam medik", http.StatusCreated)
	uh.Logging.Info(response)
	return c.Status(fiber.StatusCreated).JSON(response)
}

func (uh *UserHandler) VerifikasiOTPFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestOTPVerifikasi)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	verifikasiOTP, err := uh.UserRepository.OTPVerifikasiRepository(*payload)
	if err != nil || len(verifikasiOTP.Nik) == 0 {
		uh.Logging.Error(constant.VerifikasiOtpGagal)
		response := helper.APIResponseFailure(constant.VerifikasiOtpGagal.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	now := time.Now().Unix()
	fmt.Println(verifikasiOTP.Exp)

	if int64(verifikasiOTP.Exp) < int64(now) {
		uh.Logging.Error(constant.UserExpired)
		response := helper.APIResponseFailure(constant.UserExpired.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	response := helper.APIResponse("Verifikasi berhasil", http.StatusOK, verifikasiOTP)
	uh.Logging.Info("Verifikasi berhasil")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) CreateAccountFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestCreateAccountV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	if len(payload.NewPassword) < 7 {
		uh.Logging.Error(constant.PasswordLebih8Karakter)
		response := helper.APIResponseFailure(constant.PasswordLebih8Karakter.Error(), http.StatusCreated)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// CHECK APAKAH NIK SUDAH ADA
	// CEK APAKAH NIK TERSEBUT SUDAH ADA DI TABLE USER
	userDetail, _ := uh.UserRepository.CariUserByNIKRepository(payload.Nik)
	if userDetail.Nik != "" || len(userDetail.Nik) > 0 {
		uh.Logging.Info(constant.DataSudahTerdaftar)
		response := helper.APIResponseFailure(constant.DataSudahTerdaftar.Error(), http.StatusCreated)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// CHECK APAKAH STATUS KARYAWAN, LAKUKAN UPDATE PADA TABLE KARYAWAN
	if payload.UserStatus == "Karyawan" {
		// UPDATE AKUN KARYAWAN
		update, err := uh.UserRepository.UpdateAkunKaryawanRepositoryV2(*payload)

		if err != nil {
			uh.Logging.Error(constant.RegistrasiGagal)
			response := helper.APIResponseFailure(constant.RegistrasiGagal.Error(), http.StatusCreated)
			return c.Status(fiber.StatusCreated).JSON(response)
		}

		fmt.Println(update)

		// CREATE AKUN USER
		users, err := uh.UserRepository.RegistrasiUserRepositoryV2(*payload)
		if err != nil {
			uh.Logging.Error(constant.RegistrasiGagal)
			response := helper.APIResponseFailure(constant.RegistrasiGagal.Error(), http.StatusCreated)
			return c.Status(fiber.StatusCreated).JSON(response)
		}

		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, users)
		uh.Logging.Info("Registrasi berhasil")
		return c.Status(fiber.StatusOK).JSON(response)
	}

	//  CHECK APAKAH STATUS SEBAGAI PASIEN, LAKUKAN UPDATE PADA TABLE PASIEN
	if payload.UserStatus == "Pasien" {
		_, err := uh.UserRepository.UpdateAkunPasienRepositoryV2(*payload)

		if err != nil {
			uh.Logging.Error(constant.RegistrasiGagal)
			response := helper.APIResponseFailure(constant.RegistrasiGagal.Error(), http.StatusCreated)
			c.Status(fiber.StatusCreated).JSON(response)
		}

		// CREATE AKUN USER
		users, err := uh.UserRepository.RegistrasiUserRepositoryV2(*payload)

		if err != nil {
			uh.Logging.Error(constant.RegistrasiGagal)
			response := helper.APIResponseFailure(constant.RegistrasiGagal.Error(), http.StatusCreated)
			c.Status(fiber.StatusCreated).JSON(response)
		}

		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, users)
		uh.Logging.Info("Registrasi berhasil")
		return c.Status(fiber.StatusOK).JSON(response)
	}
	response := helper.APIResponse("Registrasi berhasil", http.StatusOK, "users")
	uh.Logging.Info("Registrasi berhasil")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) UpdateUserFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestUpdateProfil)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	userID := helper.GetUserIDByTokenFiber(c)

	// GET DATA USER DARI TABLE USERS
	chekUser, _ := uh.UserRepository.GetUserByIDRepository(userID)
	fmt.Println(chekUser)

	if chekUser.Status == "Karyawan" {
		// LAKUKAN UPDATE PADA TABLE KEMPLOYE
		value, err := uh.UserRepository.UpdateKaryawanByNikRepository(chekUser.Nik, *payload)
		if err != nil || value.Ktp == "" {
			uh.Logging.Error(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			return c.Status(fiber.StatusCreated).JSON(response)
		}

		// JIKA DATA-NYA ADA
		response := helper.APIResponse("Ok", http.StatusOK, value)
		uh.Logging.Info("OK")
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if chekUser.Status == "Pasien" {

		value, err := uh.UserRepository.UpdatePasienByNikRepository(chekUser.Nik, *payload)

		if err != nil || value.Nik == "" {
			uh.Logging.Error(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			return c.Status(fiber.StatusCreated).JSON(response)
		}

		msg := "Data berhasil diubah"
		response := helper.APIResponse(msg, http.StatusOK, value)
		uh.Logging.Info(msg)
		return c.Status(fiber.StatusOK).JSON(response)
	}

	response := helper.APIResponseFailure("Error", http.StatusAccepted)
	uh.Logging.Error(response)
	return c.Status(fiber.StatusAccepted).JSON(response)
}

func (uh *UserHandler) RegisterFiberHandller(c *fiber.Ctx) error {
	payload := new(dto.RequestRegiterUserV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// DI MOBILE APP, MELAKUKAN VALIDASI APAKAH NIK VALID KE SERVER BPJS
	// CEK APAKAH NIK TERSEBUT SUDAH ADA DI TABLE USER

	userDetail, _ := uh.UserRepository.CariUserByNIKRepository(payload.Nik)
	if userDetail.Nik != "" || len(userDetail.Nik) > 0 {
		response := helper.APIResponseFailure("Data Anda sebelumnya sudah terdaftar sebagai pengguna Mobile RS Fatima Ketapang. Silahkan login", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// CEK APAKAH NIK TERDAFTAR DI TABLE EMPLOYE, JIKA ADA, STATUS SEBAGAI KARYAWAN
	cekKaryawan, _ := uh.UserRepository.SearchEmployeRepository(payload.Nik)
	// CEK APAKAH NIK TERDAFTAR DI TABLE EMPLOYE, JIKA ADA, STATUS SEBAGAI PASIEN
	cekPasien, _ := uh.UserRepository.SearchPasienRepository(payload.Nik)

	// JIKA TIDAK ADA DI EMPLOYE DAN DI DPROFILE PASIEN,
	// TAMPILKAN PESAN "Silahkan Datang Kerumah Sakit Untuk Membuat Nomor Rekam Medik"

	if len(cekKaryawan.Ktp) == 0 && len(cekPasien.Nik) == 0 {
		response := helper.APIResponseFailure("Silahkan datang kerumah sakit untuk membuat nomor rekam medik", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// JIKA NIK ADA DI EMPLOYE DAN DRPROFILE PASIEN, STATUS KARYAWAN
	if len(cekKaryawan.Ktp) > 0 && len(cekPasien.Nik) > 0 {
		// SIMPAN USER SEBAGAI STATUS KARYAWAN REGISTER USER SEBAGAI KARYAWAN,
		// KIRIMKAN OTP
		topRes, _ := uh.UserRepository.CreateOPTRepositoryV2(*payload, "Karyawan")
		message := fmt.Sprintf("Kode OPT berhasil dikirimkan %s", "")
		response := helper.APIResponse(message, http.StatusOK, topRes)
		return c.Status(fiber.StatusOK).JSON(response)
	}

	if len(cekKaryawan.Ktp) > 0 {
		// SIMPAN USER SEBAGAI STATUS KARYAWAN
		karyawan, _ := uh.UserRepository.RegisterKaryawanRepositoryV2(*payload)
		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, karyawan)
		return c.Status(fiber.StatusOK).JSON(response)
	}

	// CEK APAKAH NIK TERDAFTAR DI DPROFILE PASIEN, JIKA ADA, STATUS SEBAGAI PASIEN
	if len(cekPasien.Nik) > 0 {
		// SIMPAN USER SEBAGAI STATUS PASIEN
		pasien, _ := uh.UserRepository.RegisterPasienRepositoryV2(*payload, cekPasien.Id)
		response := helper.APIResponse("Registrasi berhasil", http.StatusOK, pasien)
		return c.Status(fiber.StatusOK).JSON(response)
	}

	response := helper.APIResponseFailure("Silahkan datang kerumah sakit untuk membuat nomor rekam medik", http.StatusCreated)
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) AlamatFiberHandler(c *fiber.Ctx) error {
	userID := helper.GetUserIDByTokenFiber(c)

	// GET DATA USER DARI TABLE USERS
	userDetail, _ := uh.UserRepository.GetUserByIDRepository(userID)

	// GET USERS
	detail, _ := uh.UserRepository.AlamatUserRepository(userDetail.Nik)

	if len(detail) == 0 {
		msg := "Data kosong"
		uh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	m := map[string]any{}
	m["list"] = detail

	response := helper.APIResponse("Ok", http.StatusOK, m)
	uh.Logging.Info("OK")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) SimpanAlamatFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestAlamatUserV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	userID := helper.GetUserIDByTokenFiber(c)

	// GET DATA USER DARI TABLE USERS
	userDetail, _ := uh.UserRepository.GetUserByIDRepository(userID)

	// Simpan alamat User
	errs = uh.UserRepository.SaveAlamatUserRepositoryV2(*payload, userDetail.Nik)
	if errs != nil {
		msg := "Data gagal disimpan"
		response := helper.APIResponseFailure(msg, http.StatusCreated)
		uh.Logging.Info(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// GET USERS
	detail, _ := uh.UserRepository.AlamatUserRepository(userDetail.Nik)

	if len(detail) == 0 {
		msg := "Data kosong"
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		uh.Logging.Info(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	m := map[string]any{}
	m["list"] = detail

	response := helper.APIResponse("Ok", http.StatusOK, m)
	uh.Logging.Info("OK")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) ChangePasswordFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestUpdatePasswordV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	userID := helper.GetUserIDByTokenFiber(c)

	// CHECK APAKAH PASSWORD SEBELUMNYA SAMA DENGAN PASSWORD REQUEST
	errq := uh.UserUseCase.ChangePasswordUsecase(userID, payload.NewPassword, payload.OldPassword)

	if errq != nil {
		response := helper.APIResponseFailure(errq.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	message := fmt.Sprintf("Password berhasil diubah%s,", "")

	uh.Logging.Info(message)
	response := helper.APIResponseFailure(message, http.StatusOK)
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) CreateNewPasswordByNIKFiber(c *fiber.Ctx) error {
	payload := new(dto.CreateNewPasswordByNIK)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	if len(payload.NewPassword) < 5 {
		message := fmt.Sprintf("Password terdiri setidaknya 6(enam) karakter %s", "")
		uh.Logging.Info(message)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	passwordHash, _ := bcrypt.GenerateFromPassword([]byte(payload.NewPassword), bcrypt.MinCost)

	// UPDATE PASSWORD USER BY NIK
	errs = uh.UserRepository.UpdatePasswordUserByNIKRepository(string(passwordHash), payload.Nik)

	if errs != nil {
		message := fmt.Sprintf("Password gagal diubah %s", "")
		uh.Logging.Info(message)
		response := helper.APIResponseFailure(message, http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	message := fmt.Sprintf("Password berhasil dibuat%s,", "")
	response := helper.APIResponseFailure(message, http.StatusOK)
	uh.Logging.Info(message)
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) HistoryAbsenFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestHistoryAbsensiV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	userID := helper.GetUserIDByTokenFiber(c)

	riwayat, err := uh.UserRepository.RiwayatAbsenRepositoryV2(userID, *payload)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	if len(riwayat) == 0 {
		uh.Logging.Error(constant.DataKosong)
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	} else {
		uh.Logging.Info("OK")
		response := helper.APIResponse("Ok", http.StatusOK, riwayat)
		return c.Status(fiber.StatusOK).JSON(response)
	}
}

func (uh *UserHandler) DeleteAlamatFiberHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestDeleteAlamatV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// GET DATA USER DARI TABLE USERS
	userID := helper.GetUserIDByTokenFiber(c)

	userDetail, _ := uh.UserRepository.GetUserByIDRepository(userID)

	// Simpan alamat User
	errs = uh.UserRepository.DeleteAlamatUserRepositoryV2(*payload)

	if errs != nil {
		msg := "Data gagal disimpan"
		uh.Logging.Error(msg)
		response := helper.APIResponseFailure(msg, http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// GET ALAMAT USERS
	detail, _ := uh.UserRepository.AlamatUserRepository(userDetail.Nik)

	if len(detail) == 0 {
		msg := "Data kosong"
		uh.Logging.Info(msg)
		response := helper.APIResponseFailure(msg, http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	m := map[string]any{}
	m["list"] = detail

	response := helper.APIResponse("Ok", http.StatusOK, m)
	uh.Logging.Info("OK")
	return c.Status(fiber.StatusOK).JSON(response)
}

func (uh *UserHandler) HistoryAbsenUserHandler(c *fiber.Ctx) error {
	payload := new(dto.RequestHistoryAbsensiV2)
	errs := c.BodyParser(&payload)

	if errs != nil {
		response := helper.APIResponseFailure("Data tidak lengkap", http.StatusCreated)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	validate := validator.New()

	if errs := validate.Struct(payload); errs != nil {
		errors := helper.FormatValidationError(errs)
		response := helper.APIResponse("Error", http.StatusAccepted, errors)
		uh.Logging.Error(response)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	// GET DATA USER DARI TABLE USERS
	userID := helper.GetUserIDByTokenFiber(c)

	riwayat, err := uh.UserRepository.RiwayatAbsenRepositoryV2(userID, *payload)

	if err != nil {
		uh.Logging.Error(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		return c.Status(fiber.StatusAccepted).JSON(response)
	}

	if len(riwayat) == 0 {
		uh.Logging.Error(constant.DataKosong)
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		return c.Status(fiber.StatusAccepted).JSON(response)
	} else {
		uh.Logging.Info("OK")
		response := helper.APIResponse("Ok", http.StatusOK, riwayat)
		return c.Status(fiber.StatusOK).JSON(response)
	}
}
