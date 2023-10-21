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

	apiV1.Post("absen-masuk", rest.JWTProtected(), s.UserHandler.AbsensiMasukFiberHandler)

	// AUTH
	apiV1.Post("sign-in", s.UserHandler.SignInNiWithDeviceUserFiberHandler)
	apiV2.Get("sign-in", s.UserHandler.SignInByNikWithDevicesFiberHandler)
	apiV1.Post("session", rest.JWTProtected(), s.UserHandler.UserSessionFiberHandler)
	apiV1.Get("last-absen", s.UserHandler.LastAbsensiFiberHandler)

	// API PUBLIC DATA PROVINSI,
	apiV1.Get("provinsi", s.RegionalHandler.GetAllProvinsiFiberHandler)
	apiV1.Get("prov-kab/:namaProv", s.RegionalHandler.GetProvAndKabFiberHandler)
	apiV1.Get("/kecamatan-kab/:namaKab", s.RegionalHandler.GetKabAndKecFiberHandler)
	apiV1.Get("/kelurahan-kec/:namaKec", s.RegionalHandler.GetKelurahanByKecFiberHandler)

	err := app.Listen(os.Getenv("DEPLOY_PORT"))
	exception.PanicIfNeeded(err)
}
