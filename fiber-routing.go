package main

import (
	"absensi_api/app/rest"
	"absensi_api/config"
	"absensi_api/exception"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/favicon"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/sirupsen/logrus"
)

func (s *Service) RoutingFiberAndListen(Logging *logrus.Logger, Store *session.Store) {
	app := fiber.New(config.NewFiberConfig())

	app.Use(cors.New())

	app.Use(recover.New())

	app.Use(favicon.New(favicon.Config{File: "./favicon.ico", URL: "/favicon.ico"}))

	app.Use(logger.New())

	app.Static("/app/v1/files/jurnal/", "./files/jurnal/", fiber.Static{
		Compress:      true,
		ByteRange:     true,
		Browse:        true,
		CacheDuration: 10 * time.Second,
		MaxAge:        3600,
	})

	app.Static("/app/v1/files/jurnal_test/", "./files/jurnal_test/", fiber.Static{
		Compress:      true,
		ByteRange:     true,
		Browse:        true,
		CacheDuration: 10 * time.Second,
		MaxAge:        3600,
	})

	app.Static("/app/v1/files/profil/", "./files/profil/", fiber.Static{
		Compress:      true,
		ByteRange:     true,
		Browse:        true,
		CacheDuration: 10 * time.Second,
		MaxAge:        3600,
	})

	app.Static("/app/v1/files/logo/", "./files/logo/", fiber.Static{
		Compress:      true,
		ByteRange:     true,
		Browse:        true,
		CacheDuration: 10 * time.Second,
		MaxAge:        3600,
	})

	app.Static("/app/v1/files/assets/", "./files/assets/", fiber.Static{
		Compress:      true,
		ByteRange:     true,
		Browse:        true,
		CacheDuration: 10 * time.Second,
		MaxAge:        3600,
	})

	app.Static("/app/v1/files/app/", "./files/app/", fiber.Static{
		Compress:      true,
		ByteRange:     true,
		Browse:        true,
		CacheDuration: 10 * time.Second,
		MaxAge:        3600,
	})

	apiV1 := app.Group("/app/v1/")
	apiV2 := app.Group("/app/v2/")

	// UPLOAD FILE LOKALIS
	apiV1.Post("upload-jurnal", s.FilesHandler.UploadJurnalFiberHandler)
	apiV1.Post("upload-jurnal-test", s.FilesHandler.UploadJurnalTestFiberHandler)
	apiV1.Post("upload-profil", s.FilesHandler.UploadPhotoProfileFiberHandler)
	apiV1.Post("upload-logo", s.FilesHandler.UploadPhotoLogoFiberHandler)

	// UPLOAD IMAGES UNTUK APLIKASI KANTIN //
	apiV1.Post("upload-assets", s.FilesHandler.UploadAssetsFiberHandler)

	// AUTH LOGIN USER LOGIN USER
	apiV1.Post("sign-in", s.UserHandler.SignInNiWithDeviceUserFiberHandler)
	apiV2.Get("sign-in", s.UserHandler.SignInByNikWithDevicesFiberHandler)
	apiV1.Post("session", rest.JWTProtected(), s.UserHandler.UserSessionFiberHandler)
	apiV1.Get("last-absen", s.UserHandler.LastAbsensiFiberHandler)

	// API PUBLIC DATA PROVINSI,
	apiV1.Get("provinsi", s.RegionalHandler.GetAllProvinsiFiberHandler)
	apiV1.Get("prov-kab/:namaProv", s.RegionalHandler.GetProvAndKabFiberHandler)
	apiV1.Get("kecamatan-kab/:namaKab", s.RegionalHandler.GetKabAndKecFiberHandler)
	apiV1.Get("kelurahan-kec/:namaKec", s.RegionalHandler.GetKelurahanByKecFiberHandler)

	// ABSENSI API PROTECTED ABSENSI
	apiV1.Post("absen-masuk", rest.JWTProtected(), s.UserHandler.AbsensiMasukFiberHandler)
	apiV1.Post("absen-keluar", rest.JWTProtected(), s.UserHandler.AbsensiKeluarFiberHandler)
	apiV1.Post("history-absen", rest.JWTProtected(), s.UserHandler.HistoryAbsenFiberHandler)
	apiV1.Post("history-absen-user", rest.JWTProtected(), s.UserHandler.HistoryAbsenUserHandler)

	// VERSION
	apiV1.Get("version", s.VersionHandler.GetVersionFiberHandler)
	apiV1.Get("lokasi-absensi", s.AcctHandler.GetLokasiCabangFiberHandler)
	apiV1.Post("save-area-absensi", rest.JWTProtected(), s.UserHandler.SaveAreaAbsensiFiberHandler)

	// AUTHENTICATION
	apiV1.Post("lupa-password", s.UserHandler.LupaPasswordFiberHandler)
	apiV1.Post("register", s.UserHandler.RegisterFiberHandler)
	apiV1.Post("verifikasi-otp", s.UserHandler.VerifikasiOTPFiberHandler)
	apiV1.Post("create-account", s.UserHandler.CreateAccountFiberHandler)
	apiV1.Post("change-password", rest.JWTProtected(), s.UserHandler.ChangePasswordFiberHandler)
	apiV1.Post("create-new-password", s.UserHandler.CreateNewPasswordByNIKFiber)

	// REGISTRASI VERIFIKASI DATA
	apiV1.Post("verifikasi-data", s.UserHandler.VerifikasiDataFiberHandler)
	apiV1.Post("resend-otp", rest.JWTProtected(), s.UserHandler.ResendKodeOTPFiberHandler)
	apiV1.Post("verify-otp", rest.JWTProtected(), s.UserHandler.VerifyKodeOtpFiberHandler)
	apiV1.Post("create-account-user", rest.JWTProtected(), s.UserHandler.CreateAccountUserFiberHandler)

	// AUTHENTICATION API FOR AUTH
	apiV1.Post("avatar", rest.JWTProtected(), s.UserHandler.UploadAvatarFiberHandler)
	apiV1.Post("update-profile", rest.JWTProtected(), s.UserHandler.UpdateUserFiberHandler)

	// ALAMAT
	apiV1.Get("alamat", rest.JWTProtected(), s.UserHandler.AlamatFiberHandler)
	apiV1.Post("alamat-save", rest.JWTProtected(), s.UserHandler.SimpanAlamatFiberHandler)
	apiV1.Post("alamat-delete", rest.JWTProtected(), s.UserHandler.DeleteAlamatFiberHandler)

	// GET ALL KODE CAB
	apiV1.Get("kode-cab", s.AcctHandler.OnGetAllKodeCabangFiberHandler)
	apiV1.Get("file-jurnal", s.FilesHandler.OnGetFileJurnalHandler)
	// FiberRoutingFile(Logging, Store, apiV1, s)

	err := app.Listen(os.Getenv("DEPLOY_PORT"))
	exception.PanicIfNeeded(err)
}
