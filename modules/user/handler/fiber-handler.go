package handler

import (
	"absensi_api/app/rest"
	"absensi_api/modules/user/dto"
	"absensi_api/pkg/helper"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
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

	user, err := uh.UserUseCase.SignInNiWithDeviceUserUsecase(payload.Password, payload.Password, payload.TokenDevices)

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
		dev, err := uh.UserRepository.SaveDeviceUser(c, *payload, chekUser.IdUser)
		if err != nil {
			fmt.Println(err.Error())
		}
		fmt.Print(dev)
	}

	m := map[string]any{}
	if chekUser.Status == "Karyawan" {
		// AMBIL DATA DARI TABLE KEMPLOYE
		karyawan, _ := uh.UserRepository.CariKaryawanByNIK(c, chekUser.Nik)

		// Generate TOKEN
		// CHECK SHIFT USER HARI INI
		shiftUser, _ := uh.UserRepository.GetShiftByNIK(c, payload.Nik)

		token, _ := rest.GenerateTokenUser(chekUser)
		instansi, _ := uh.UserRepository.IntansiUser(c)
		karyawan.Token = token["token"]
		karyawan.Shift = shiftUser.Sift
		karyawan.RefreshToken = token["refresh_token"]

		if karyawan.Filephoto == "" {
			karyawan.Filephoto = "images/default_image.png"
		}

		// Tambahkan data alamat
		alamat, _ := uh.UserRepository.GetAlamat(c, chekUser.Alamat)

		m["status"] = "Karyawan"
		m["users"] = karyawan
		m["instansi"] = instansi
		m["alamat"] = alamat

	}

	if chekUser.Status == "Pasien" {
		pasien, _ := uh.UserRepository.CariPasienByNIK(c, chekUser.Nik)

		token, _ := rest.GenerateTokenUser(chekUser)
		instansi, _ := uh.UserRepository.IntansiUser(c)
		pasien.Token = token["token"]
		pasien.RefreshToken = token["refresh_token"]
		if pasien.LinkFoto == "" {
			pasien.LinkFoto = "images/default_image.png"
		}

		// Tambahkan data alamat
		alamat, _ := uh.UserRepository.GetAlamat(c, chekUser.Alamat)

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
	userID := c.Locals("userID").(int)

	riwayat, err := uh.UserRepository.RiwayatAbsenWithLimitRepository(userID)

	if err != nil {
		response := helper.APIResponseFailure("Token tidak boleh kosong", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	response := helper.APIResponse("Success", http.StatusOK, riwayat)
	uh.Logging.Info("Success")
	return c.Status(fiber.StatusOK).JSON(response)
}
