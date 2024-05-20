package main

import (
	"absensi_api/app/rest"
	"absensi_api/pkg/helper"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (s *Service) RoutingAndListen(Logging *logrus.Logger) {

	router := gin.Default()

	gin.SetMode(gin.ReleaseMode)

	// USER LOGGER MIDDLEWARE
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"https://vincentcore.co.id"},
		AllowMethods:     []string{"PUT", "PATCH"},
		AllowHeaders:     []string{"Origin"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		AllowOriginFunc: func(origin string) bool {
			return origin == "https://github.com"
		},
		MaxAge: 12 * time.Hour,
	}))

	router.Use(rest.GlobalErrorHandler())

	router.Use(static.Serve("/apps/images", static.LocalFile("./images", true)))

	api := router.Group("app")
	apiPublic := api.Group("")
	apiPublicV2 := api.Group("/v2")

	// API PROTECTED
	apiProtected := api.Group("")
	apiProtectedOTP := api.Group("")
	apiProtected.Use(rest.JwtVerifyProtected())
	apiProtectedOTP.Use(rest.JwtVerifyOTP())

	// API PROTECTED ABSENSI
	apiProtected.POST("/absen-masuk", s.UserHandler.AbsensiMasuk)
	apiProtected.POST("/absen-keluar", s.UserHandler.AbsensiKeluar)
	apiProtected.POST("/history-absen", s.UserHandler.HistoryAbsen)

	// VERSI APLIKASI
	// GET LOKASI ABSENSI
	// SIMPAN AREA ABSENSI
	apiPublic.GET("/version", s.VersionHandler.GetVersion)
	apiPublic.GET("/lokasi-absensi", s.AcctHandler.GetLokasiCabang)
	apiProtectedOTP.POST("/save-area-absensi", s.UserHandler.SaveAreaAbsensi)

	// REGISTRASI USER
	// CRATE AKUN BY PASSWORD
	apiPublic.POST("/verifikasi-data", s.UserHandler.VerifikasiData)
	apiProtectedOTP.POST("/resend-otp", s.UserHandler.ResendKodeOTP)
	// apiProtectedOTP.POST("/verify-otp", s.UserHandler.VerifyKodeOtp)
	apiProtectedOTP.POST("/create-account-user", s.UserHandler.CreateAccountUser)

	// AUTH
	apiPublic.POST("/sign-in", s.UserHandler.SignInNiWithDeviceUser)
	apiPublicV2.GET("/sign-in", s.UserHandler.SignInByNikWithDevices)
	apiProtected.POST("/session", s.UserHandler.UserSession)
	apiProtected.GET("/last-absen", s.UserHandler.LastAbsensi)

	// NEW AUTHENTICATION
	// NEW ABSENSI

	// AUTHENTICATION API FOR AUTH
	apiProtected.POST("/avatar", s.UserHandler.UploadAvatar)
	apiProtected.POST("/update-profile", s.UserHandler.UpdateUser)

	apiPublic.POST("/lupa-password", s.UserHandler.LupaPassword)
	apiPublic.POST("/register", s.UserHandler.Register)
	apiPublic.POST("/verifikasi-otp", s.UserHandler.VerifikasiOTP)
	apiPublic.POST("/create-account", s.UserHandler.CreateAccount)
	apiProtected.POST("/change-password", s.UserHandler.ChangePassword)
	apiPublic.POST("/create-new-password", s.UserHandler.CreateNewPasswordByNIK)

	// ALAMAT
	apiProtected.GET("/alamat", s.UserHandler.Alamat)
	apiProtected.POST("/alamat-save", s.UserHandler.SimpanAlamat)
	apiProtected.POST("/alamat-delete", s.UserHandler.DeleteAlamat)
	apiProtected.POST("/change-alamat-user", s.UserHandler.ChangeAlamatUser)

	// API PUBLIC DATA PROVINSI,
	apiPublic.GET("/provinsi", s.RegionalHandler.GetAllProvinsi)
	apiPublic.GET("/prov-kab/:namaProv", s.RegionalHandler.GetProvAndKab)
	apiPublic.GET("/kecamatan-kab/:namaKab", s.RegionalHandler.GetKabAndKec)
	apiPublic.GET("/kelurahan-kec/:namaKec", s.RegionalHandler.GetKelurahanByKec)

	// API PUBLIC ACCT
	// apiPublic.GET("/kode-cab", s.AcctHandler.OnGetAllKodeCabangFiberHandler)

	// JIKA TIDA ADA ROUTE
	router.NoRoute(func(ctx *gin.Context) {
		response := helper.APIResponseFailure("error", http.StatusCreated)
		ctx.JSON(http.StatusCreated, response)
	})

	router.Run(os.Getenv("DEPLOY_PORT"))
}
