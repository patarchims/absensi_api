package rest

import (
	"absensi_api/modules/user"
	"absensi_api/pkg/helper"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Middleware interface {
	GenerateToken(users user.ApiUser) (map[string]string, error)
	JwtVerify() gin.Context
	ParseToken(tokenString string) jwt.MapClaims
}

type jwtMidleware struct {
}

func NewMiddleware() *jwtMidleware {
	return &jwtMidleware{}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "*")

		if c.Request.Method == "OPTIONS" {
			c.Writer.Write([]byte("allowed"))
			return
		}

		c.Next()
	}
}

func GlobalErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				response := helper.APIResponseFailure("Internal Server Error", http.StatusInternalServerError)
				c.JSON(http.StatusInternalServerError, response)
			}
		}()
		c.Next()
	}
}

var SecretKey = os.Getenv("SECRET_KEY")

// GenerateTokenPair
func GenerateTokenPair(users user.ApiUser) (map[string]string, error) {
	// Create token
	token := jwt.New(jwt.SigningMethodHS256)

	// Set claims
	// This is the information which frontend can use
	// The backend can also decode the token and get admin etc.
	claims := token.Claims.(jwt.MapClaims)
	// ENDCODE STRING ID USER
	// var encodedString = base64.StdEncoding.EncodeToString([]byte(users.ID))
	claims["user_id"] = users.ID
	claims["username"] = users.Username
	claims["exp"] = time.Now().Add(time.Hour * 24).Unix()

	// Generate encoded token and send it as response.
	// The signing string should be secret (a generated UUID works too)
	t, err := token.SignedString([]byte(SecretKey))
	if err != nil {
		return nil, err
	}

	// REFRESH TOKEN NOT USE
	refreshToken := jwt.New(jwt.SigningMethodHS256)
	rtClaims := refreshToken.Claims.(jwt.MapClaims)
	rtClaims["username"] = users.Username
	rtClaims["user_id"] = users.ID
	rtClaims["exp"] = time.Now().Add(time.Hour * 360).Unix()

	resf := ""
	resf, err = refreshToken.SignedString([]byte(SecretKey))
	if err != nil {
		return nil, err
	}

	return map[string]string{
		"token":         t,
		"refresh_token": resf,
	}, nil
}

func GenerateTokenUser(users user.Users) (map[string]string, error) {
	// Create token
	token := jwt.New(jwt.SigningMethodHS256)

	// Set claims
	// This is the information which frontend can use
	// The backend can also decode the token and get admin etc.
	claims := token.Claims.(jwt.MapClaims)
	// ENDCODE STRING ID USER
	// var encodedString = base64.StdEncoding.EncodeToString([]byte(users.ID))
	claims["user_id"] = users.IdUser
	claims["nik"] = users.Nik
	claims["exp"] = time.Now().Add(time.Hour * 120).Unix()

	// Generate encoded token and send it as response.
	// The signing string should be secret (a generated UUID works too)
	t, err := token.SignedString([]byte(SecretKey))
	if err != nil {
		return nil, err
	}

	// REFRESH TOKEN NOT USE
	refreshToken := jwt.New(jwt.SigningMethodHS256)
	rtClaims := refreshToken.Claims.(jwt.MapClaims)
	rtClaims["nik"] = users.Nik
	rtClaims["user_id"] = users.IdUser
	rtClaims["exp"] = time.Now().Add(time.Hour * 24).Unix()

	resf := ""
	resf, err = refreshToken.SignedString([]byte(SecretKey))
	if err != nil {
		return nil, err
	}

	return map[string]string{
		"token":         t,
		"refresh_token": resf,
	}, nil
}

func JwtVerify() gin.HandlerFunc {
	return func(c *gin.Context) {

		type requestHeader struct {
			Token string `header:"x-token" binding:"required"`
		}

		r := new(requestHeader)
		c.ShouldBindHeader(&r)

		data, err := jwt.Parse(r.Token, func(token *jwt.Token) (interface{}, error) {
			return []byte(SecretKey), nil
		})

		if err != nil {
			response := helper.APIResponseFailure("Token Expired", http.StatusCreated)
			c.AbortWithStatusJSON(http.StatusCreated, response)
			return
		}

		claim, ok := data.Claims.(jwt.MapClaims)

		if !ok || !data.Valid {
			response := helper.APIResponseFailure("Token Expired", http.StatusCreated)
			c.AbortWithStatusJSON(http.StatusCreated, response)
			return
		}

		// SET USER ID
		userID := int(claim["user_id"].(float64))
		fmt.Println("USer ID")
		fmt.Println(userID)
		c.Set("userID", userID)

		c.Next()
	}
}

func JwtVerifyProtected() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if !strings.Contains(authHeader, "Bearer") {
			response := helper.APIResponse("Unauthorized", http.StatusUnauthorized, nil)
			c.AbortWithStatusJSON(http.StatusUnauthorized, response)
			return
		}

		tokenString := ""
		arrayToken := strings.Split(authHeader, " ")
		if len(arrayToken) == 2 {
			tokenString = arrayToken[1]
		}

		data, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(SecretKey), nil
		})

		if err != nil {
			response := helper.APIResponseFailure("Token expired", http.StatusCreated)
			c.AbortWithStatusJSON(http.StatusCreated, response)
			return
		}

		claim, ok := data.Claims.(jwt.MapClaims)

		if !ok || !data.Valid {
			response := helper.APIResponseFailure("Token expired", http.StatusCreated)
			c.AbortWithStatusJSON(http.StatusCreated, response)
			return
		}

		// SET USER ID
		userID := string(claim["userID"].(string))
		c.Set("userID", userID)

		c.Next()
	}
}

func JwtVerifyOTP() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if !strings.Contains(authHeader, "Bearer") {
			response := helper.APIResponse("Unauthorized", http.StatusUnauthorized, nil)
			c.AbortWithStatusJSON(http.StatusUnauthorized, response)
			return
		}

		tokenString := ""
		arrayToken := strings.Split(authHeader, " ")
		if len(arrayToken) == 2 {
			tokenString = arrayToken[1]
		}

		data, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(SecretKey), nil
		})

		if err != nil {
			response := helper.APIResponseFailure("Kode OTP Expired", http.StatusCreated)
			c.AbortWithStatusJSON(http.StatusCreated, response)
			return
		}

		claim, ok := data.Claims.(jwt.MapClaims)

		if !ok || !data.Valid {
			response := helper.APIResponseFailure("Kode OTP Expired", http.StatusCreated)
			c.AbortWithStatusJSON(http.StatusCreated, response)
			return
		}

		// SET USER ID
		userID := string(claim["userID"].(string))
		c.Set("userID", userID)

		c.Next()
	}
}

func ParseToken(tokenString string) jwt.MapClaims {
	//Parse token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(SecretKey), nil
	})
	if err != nil {
		return nil
	}
	return token.Claims.(jwt.MapClaims)
}

func GenerateUserToken(idUser string) (map[string]string, error) {
	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)

	var userID = base64.StdEncoding.EncodeToString([]byte(idUser))

	claims["userID"] = userID
	claims["exp"] = time.Now().Add(time.Minute * 5).Unix()

	t, err := token.SignedString([]byte(SecretKey))
	if err != nil {
		return nil, err
	}

	// REFRESH TOKEN NOT USE
	refreshToken := jwt.New(jwt.SigningMethodHS256)
	rtClaims := refreshToken.Claims.(jwt.MapClaims)
	rtClaims["userID"] = userID
	rtClaims["exp"] = time.Now().Add(time.Hour * 24).Unix()

	resf := ""
	resf, err = refreshToken.SignedString([]byte(SecretKey))
	if err != nil {
		return nil, err
	}

	return map[string]string{
		"token":         t,
		"refresh_token": resf,
	}, nil
}

func jwtError(c fiber.Ctx, err error) error {
	// Return status 401 and failed authentication error.
	if err.Error() == "Missing or malformed JWT" {
		response := helper.APIResponseFailure("Token Failed", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// Return status 401 and failed authentication error.
	fmt.Println("Token Invalid")
	return c.Status(fiber.StatusCreated).JSON(helper.APIResponseFailure("Token invalid", http.StatusCreated))
}

func jwtSuccess(c fiber.Ctx) error {
	authHeader := c.Get("Authorization")

	if !strings.Contains(authHeader, "Bearer") {
		response := helper.APIResponseFailure("Unauthorized", http.StatusUnauthorized)
		return c.Status(fiber.StatusUnauthorized).JSON(response)
	}

	tokenString := ""

	arrayToken := strings.Split(authHeader, " ")
	if len(arrayToken) == 2 {
		tokenString = arrayToken[1]
	}

	data, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(SecretKey), nil
	})

	if err != nil {
		response := helper.APIResponseFailure("Token Expired", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)

	}

	claim, ok := data.Claims.(jwt.MapClaims)

	if !ok || !data.Valid {
		response := helper.APIResponseFailure("Token Expired", http.StatusCreated)
		return c.Status(fiber.StatusCreated).JSON(response)
	}

	// SET USER ID
	userID := string(claim["userID"].(string))

	if err != nil {
		panic(err)
	}

	c.Locals("userID", userID)

	return c.Next()
}

func JWTProtected() fiber.Handler {
	signingKey := []byte(os.Getenv("JWT_SECRET_KEY"))

	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")

		arrayToken := strings.Split(authHeader, " ")
		if len(arrayToken) != 2 || arrayToken[0] != "Bearer" || arrayToken[1] == "" {
			return jwtError(c, errors.New("Missing or malformed JWT"))
		}

		tokenString := arrayToken[1]

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			if t.Method.Alg() != "HS256" {
				return nil, fmt.Errorf("Unexpected jwt signing method=%v", t.Header["alg"])
			}
			return signingKey, nil
		})

		if err != nil || !token.Valid {
			if err == nil {
				err = errors.New("Invalid or expired JWT")
			}
			return jwtError(c, err)
		}

		c.Locals("user", token)
		return jwtSuccess(c)
	}
}

func JWTVeifyHandler(Logging *logrus.Logger) fiber.Handler {

	return func(c fiber.Ctx) error {

		var token = c.Get("x-token")

		if token == "" {
			Logging.Error("Token Expired")
			response := helper.APIResponseFailure("Token harus diisi", http.StatusCreated)
			return c.Status(fiber.StatusCreated).JSON(response)
		}

		_, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
			return []byte(SecretKey), nil
		})

		if err != nil {
			Logging.Error("Token Expired")
			response := helper.APIResponseFailure("Token Expired", http.StatusCreated)
			return c.Status(fiber.StatusCreated).JSON(response)
		}

		return c.Next()
	}

}
