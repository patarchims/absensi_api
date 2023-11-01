package main

import (
	"absensi_api/app/rest"
	"absensi_api/config"
	"absensi_api/exception"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/favicon"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/monitor"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/sirupsen/logrus"
)

func (s *Service) RoutingFiberAndListen(Logging *logrus.Logger) {
	app := fiber.New(config.NewFiberConfig())

	app.Use(cors.New())

	app.Use(recover.New())

	app.Use(favicon.New(favicon.Config{
		File: "./favicon.ico",
		URL:  "/favicon.ico",
	}))

	app.Use(logger.New())

	apiV1 := app.Group("/app/v1/")
	apiV2 := app.Group("/app/v2/")

	// AUTH
	apiV1.Post("sign-in", s.UserHandler.SignInNiWithDeviceUserFiberHandler)
	apiV2.Get("sign-in", s.UserHandler.SignInByNikWithDevicesFiberHandler)
	apiV1.Post("session", rest.JWTProtected(), s.UserHandler.UserSessionFiberHandler)
	apiV1.Get("last-absen", s.UserHandler.LastAbsensiFiberHandler)

	// API PUBLIC DATA PROVINSI,
	apiV1.Get("provinsi", s.RegionalHandler.GetAllProvinsiFiberHandler)
	apiV1.Get("prov-kab/:namaProv", s.RegionalHandler.GetProvAndKabFiberHandler)
	apiV1.Get("kecamatan-kab/:namaKab", s.RegionalHandler.GetKabAndKecFiberHandler)
	apiV1.Get("kelurahan-kec/:namaKec", s.RegionalHandler.GetKelurahanByKecFiberHandler)

	// ABSENSI // API PROTECTED ABSENSI
	apiV1.Post("absen-masuk", rest.JWTProtected(), s.UserHandler.AbsensiMasukFiberHandler)
	apiV1.Post("absen-keluar", rest.JWTProtected(), s.UserHandler.AbsensiKeluarFiberHandler)
	// apiV1.Post("history-absen", rest.JWTProtected(), s.UserHandler.HistoryAbsen)

	// VERSI APLIKASI
	// GET LOKASI ABSENSI
	// SIMPAN AREA ABSENSI
	apiV1.Get("version", s.VersionHandler.GetVersionFiberHandler)
	apiV1.Get("lokasi-absensi", s.AcctHandler.GetLokasiCabangFiberHandler)
	apiV1.Post("save-area-absensi", s.UserHandler.SaveAreaAbsensiFiberHandler)

	// REGISTRASI USER CREATE AKUN BY PASSWORD
	apiV1.Post("verifikasi-data", s.UserHandler.VerifikasiDataFiberHandler)
	apiV1.Post("resend-otp", rest.JWTProtected(), s.UserHandler.ResendKodeOTPFiberHandler)
	apiV1.Post("verify-otp", rest.JWTProtected(), s.UserHandler.VerifyKodeOtpFiberHandler)
	apiV1.Post("create-account-user", rest.JWTProtected(), s.UserHandler.CreateAccountUserFiberHandler)

	// NEW AUTHENTICATION NEW ABSENSI

	// AUTHENTICATION API FOR AUTH
	apiV1.Post("avatar", rest.JWTProtected(), s.UserHandler.UploadAvatarFiberHandler)
	apiV1.Post("update-profile", rest.JWTProtected(), s.UserHandler.UpdateUserFiberHandler)

	// apiPublic.POST("/lupa-password", s.UserHandler.LupaPassword)
	apiV1.Post("register", s.UserHandler.RegisterFiberHandller)
	// apiPublic.POST("/verifikasi-otp", s.UserHandler.VerifikasiOTP)
	// apiPublic.POST("/create-account", s.UserHandler.CreateAccount)
	// apiProtected.POST("/change-password", s.UserHandler.ChangePassword)
	// apiPublic.POST("/create-new-password", s.UserHandler.CreateNewPasswordByNIK)

	// ALAMAT
	apiV1.Get("alamat", rest.JWTProtected(), s.UserHandler.AlamatFiberHandler)
	apiV1.Post("/alamat-save", rest.JWTProtected(), s.UserHandler.SimpanAlamatFiberHandler)
	// apiProtected.POST("/alamat-delete", s.UserHandler.DeleteAlamat)
	// apiProtected.POST("/change-alamat-user", s.UserHandler.ChangeAlamatUser)

	// // API PUBLIC DATA PROVINSI,
	// apiV1.GET("/prov-kab/:namaProv", s.RegionalHandler.GetProvAndKab)
	// apiPublic.GET("/kecamatan-kab/:namaKab", s.RegionalHandler.GetKabAndKec)
	// apiPublic.GET("/kelurahan-kec/:namaKec", s.RegionalHandler.GetKelurahanByKec)

	// ROUTING MATRIC
	// MONITORING
	apiV1.Get("metrics", monitor.New(monitor.Config{Title: "Absensi Monitoring"}))

	err := app.Listen(os.Getenv("DEPLOY_PORT"))
	exception.PanicIfNeeded(err)
}
