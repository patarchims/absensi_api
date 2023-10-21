package helper

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/gin-contrib/multitemplate"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/vonage/vonage-go-sdk"
	"golang.org/x/crypto/bcrypt"
	"gopkg.in/gomail.v2"
)

type Response struct {
	Data interface{} `json:"response"`
	Meta Meta        `json:"metadata"`
}

type FailureResponse struct {
	Meta Meta `json:"metadata"`
}

type Meta struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	// Status  string `json:"status"`
}

func APIResponseFailure(message string, code int) FailureResponse {
	meta := Meta{
		Message: message,
		Code:    code,
	}

	jsonResponse := FailureResponse{
		Meta: meta,
	}

	return jsonResponse
}

func APIResponse(message string, code int, data interface{}) Response {
	meta := Meta{
		Message: message,
		Code:    code,
	}

	jsonResponse := Response{
		Meta: meta,
		Data: data,
	}

	return jsonResponse
}

func FormatValidationError(err error) []string {
	var errors []string

	for _, e := range err.(validator.ValidationErrors) {
		errors = append(errors, e.Error())
	}

	return errors
}

func ValidasiTanggal(req string) (isTrue bool) {
	value := "((19|20)\\d\\d)-(0?[1-9]|1[012])-(0?[1-9]|[12][0-9]|3[01])"
	re := regexp.MustCompile(value)
	return re.MatchString(req)
}

// Hash - Hash password using Bcrypt
func Hash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func GetUserIDByToken(c *gin.Context) (user string) {
	userID := c.MustGet("userID")
	var decodedByte, _ = base64.StdEncoding.DecodeString(userID.(string))
	var decodedString = string(decodedByte)
	return decodedString
}

func GetUserIDByTokenFiber(c *fiber.Ctx) (user string) {
	userID := c.Locals("userID")
	var decodedByte, _ = base64.StdEncoding.DecodeString(userID.(string))
	var decodedString = string(decodedByte)
	return decodedString
}

// CheckHash - Check if password and hash password is valid
func CheckHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

const CONFIG_SMTP_HOST = "smtp.gmail.com"
const CONFIG_SMTP_PORT = 587
const CONFIG_SENDER_NAME = "sak.kapal@gmail.com"
const CONFIG_AUTH_EMAIL = "sak.kapal@gmail.com"
const CONFIG_AUTH_PASSWORD = "xkngbwsyanoiakqo"

func SendMail(to string, cc string, otp string) {
	mailer := gomail.NewMessage()
	mailer.SetHeader("From", CONFIG_SENDER_NAME)
	mailer.SetHeader("To", to)
	mailer.SetAddressHeader("Cc", cc, "VERIFIKASI DATA")
	mailer.SetHeader("Subject", "Verifikasi Data")
	body := fmt.Sprintf("<FONT COLOR=BLACK><RIGHT>KODE OTP       : %s </RIGHT></FONT><br> ", otp)
	mailer.SetBody("text/html", body)

	dialer := gomail.NewDialer(
		CONFIG_SMTP_HOST,
		CONFIG_SMTP_PORT,
		CONFIG_AUTH_EMAIL,
		CONFIG_AUTH_PASSWORD,
	)

	err := dialer.DialAndSend(mailer)
	if err != nil {
		log.Fatal(err.Error())
	}

	log.Println("Mail sent!")
}

const API_KEY_VONAGE = "59bd523e"
const API_SECRET_VONAGE = "l2V9LHi4ZWfNWmeU"

// String URIL="https://api.nexmo.com/v1/messages";
func SendSMS(numberPhone string, kodeOTP string) {
	message := fmt.Sprintf("JANGAN BERIKAN SMS INI KE SIAPAPUN, KODE OTP ANDA ADALAH : %s", kodeOTP)
	auth := vonage.CreateAuthFromKeySecret(API_KEY_VONAGE, API_SECRET_VONAGE)
	smsClient := vonage.NewSMSClient(auth)
	response, errResp, err := smsClient.Send("RS-OTP", numberPhone, message, vonage.SMSOpts{})

	if err != nil {
		panic(err)
	}

	if response.Messages[0].Status == "0" {
		fmt.Println("Account Balance: " + response.Messages[0].RemainingBalance)
	} else {
		fmt.Println("Error code " + errResp.Messages[0].Status + ": " + errResp.Messages[0].ErrorText)
	}

	fmt.Println("OK")
}

func SendMessageWA(numberPhone string, kodeOTP string) {
	message := fmt.Sprintf("JANGAN BERIKAN SMS INI KE SIAPAPUN, KODE OTP ANDA ADALAH  *%s* , _kode ini berlaku dalam 5 menit_", kodeOTP)
	posturl := "https://api.nexmo.com/v1/messages"

	body := []byte(`{
		"from": "6281396366337",
		"to":"` + numberPhone + `",
		"channel": "whatsapp",
		"message_type": "template",
		"whatsapp": {
		  "policy": "deterministic",
		  "locale": "id"
		 },
	   "template":{
		   "name": "71e70949_cd31_453e_bacb_47e8967f93c8:kirim_pesan_umum",
		   "parameters":["` + message + `"]
		}
	 }
	 `)

	bearer := "Bearer " + os.Getenv("WHATSAPP_TOKEN")

	r, err := http.NewRequest("POST", posturl, bytes.NewBuffer(body))
	if err != nil {
		panic(err)
	}

	r.Header.Add("Content-Type", "application/json")
	r.Header.Set("Authorization", bearer)

	client := &http.Client{}
	res, err := client.Do(r)
	if err != nil {
		panic(err)
	}

	defer res.Body.Close()

	var ress map[string]interface{}

	json.NewDecoder(res.Body).Decode(&ress)

	fmt.Println("RESPONSE WHATSAPP")
	fmt.Println(ress)
}

func LayananPoli(strLayanan string) (strChange string) {
	if strLayanan == "1" {
		return "Buka"
	} else {
		return "Tutup"
	}
}

func loadTemplates(templatesDir string) multitemplate.Renderer {
	r := multitemplate.NewRenderer()

	layouts, err := filepath.Glob(templatesDir + "/layouts/*")
	if err != nil {
		panic(err.Error())
	}

	includes, err := filepath.Glob(templatesDir + "/**/*")
	if err != nil {
		panic(err.Error())
	}

	for _, include := range includes {
		layoutCopy := make([]string, len(layouts))
		copy(layoutCopy, layouts)
		files := append(layoutCopy, include)
		r.AddFromFiles(filepath.Base(include), files...)
	}
	return r
}
