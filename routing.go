package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"absensi_api/app/rest"

	_ "absensi_api/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (s *Service) RoutingAndListen() {

	router := gin.Default()

	gin.SetMode(gin.DebugMode)

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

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

	// DEFINISI IMAGES
	router.Use(static.Serve("/images/anatomi/", static.LocalFile("./images/anatomi/", true)))
	router.Use(static.Serve("/images/odontogram/", static.LocalFile("./images/odontogram/", true)))

	apiV1 := router.Group("app/v1/")
	apiPublic := apiV1.Group("")
	apiProtected := apiV1.Group("")
	apiProtected.Use(rest.JwtVerify())

	// AUTHETICATON
	apiPublic.GET("login", s.UserHandler.SignInWithUsernameAndPassword)

	// CHECK VERSION APP

	apiPublic.GET("verifikasi-user", s.UserHandler.ActivatedCode)
	apiPublic.GET("send-otp", s.UserHandler.RegisterUser)
	apiPublic.GET("verify-otp", s.UserHandler.VerifyOTP)
	apiPublic.GET("register-user", s.UserHandler.CreateAccountUser)
	apiProtected.GET("session", s.UserHandler.Session)

	//LIBRARY
	apiPublic.GET("/lib/:title", s.LibHandler.GetLibrary) // GET ALL LIBRARY WITH TITLE
	apiPublic.GET("/lib-bankdata/:kategori", s.LibHandler.GetBankData)
	apiPublic.GET("/lib-icd/", s.LibHandler.GetICD)

	apiPublic.GET("ws", func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Handle WebSocket messages
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				conn.Close()
				break
			}

			fmt.Println(msg)
		}
	})

	apiV1.GET("/documentasi/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	router.Run(os.Getenv("DEPLOY_PORT"))
}
