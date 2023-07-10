package main

import (
	"absensi_api/app/rest"
	"absensi_api/helper"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

func (s *Service) RoutingAndListen() {

	router := gin.Default()

	gin.SetMode(gin.DebugMode)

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
	apiProtected.Use(rest.JwtVerify())
	apiProtectedOTP.Use(rest.JwtVerifyOTP())

	// API PROTECTED ABSENSI
	apiProtected.POST("/absen-masuk", s.UserHandler.AbsenMasuk)
	apiProtected.POST("/absen-keluar", s.UserHandler.AbsenKeluar)
	apiProtected.POST("/history-absen", s.UserHandler.HistoryAbsen)

	// VERSI APLIKASI
	apiPublic.GET("/version", s.VersionHandler.GetVersion)

	// REGISTRASI USER
	apiPublic.POST("/verifikasi-data", s.UserHandler.VerifikasiData)
	apiProtectedOTP.POST("/resend-otp", s.UserHandler.ResendKodeOTP)
	apiProtectedOTP.POST("/verify-otp", s.UserHandler.VerifyKodeOtp)
	// apiPublic.POST("/send-otp", s.UserHandler.SendOTP)
	// 	VERIFIKASI DATA

	// API FOR AUTH
	apiProtected.POST("/avatar", s.UserHandler.UploadAvatar)
	apiProtected.POST("/update-profile", s.UserHandler.UpdateUser)

	// AUTH
	apiPublic.GET("/sign-in", s.UserHandler.SignInByNik)
	apiPublicV2.GET("/sign-in", s.UserHandler.SignInByNikWithDevices)
	apiProtected.POST("/session", s.UserHandler.Session)
	apiProtected.GET("/last-absen", s.UserHandler.LastAbsensi)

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

	// JIKA TIDA ADA ROUTE
	router.NoRoute(func(ctx *gin.Context) {
		response := helper.APIResponseFailure("error", http.StatusCreated)
		ctx.JSON(http.StatusCreated, response)

	})

	router.Run(os.Getenv("DEPLOY_PORT"))
}
