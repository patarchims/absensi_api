package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/sirupsen/logrus"
)

func FiberRoutingFile(Logging *logrus.Logger, Store *session.Store, Router fiber.Router, Services *Service) {
	apiV1 := Router.Group("/app/v1/")
	apiV1.Get("files/jurnal/:filename", Services.FilesHandler.OnGetFileJurnalHandler)
}
