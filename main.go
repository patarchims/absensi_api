package main

import (
	"absensi_api/config"
	"os"

	_ "absensi_api/docs"

	"github.com/joho/godotenv"
	log "github.com/sirupsen/logrus"

	// RME
	handlerRME "absensi_api/modules/rme/handler"
	repositoryRME "absensi_api/modules/rme/repository"

	// ANTREAN
	handlerAntrean "absensi_api/modules/antrean/handler"
	repositoryAntrean "absensi_api/modules/antrean/repository"
	antreanUseCase "absensi_api/modules/antrean/usecase"

	//SOAP
	handlerSoap "absensi_api/modules/soap/handler"
	soapMapper "absensi_api/modules/soap/mapper"
	repositorySoap "absensi_api/modules/soap/repository"
	soapUseCase "absensi_api/modules/soap/usecase"

	// USER
	handlerUser "absensi_api/modules/user/handler"
	userMapper "absensi_api/modules/user/mapper"
	repositoryUser "absensi_api/modules/user/repository"
	userUseCase "absensi_api/modules/user/usecase"

	// LIBRARY
	handlerLib "absensi_api/modules/lib/handler"
	libMapper "absensi_api/modules/lib/mapper"
	repositoryLib "absensi_api/modules/lib/repository"
	libUseCase "absensi_api/modules/lib/usecase"

	// REGIONAL
	handlerReg "absensi_api/modules/regional/handler"
	repoReg "absensi_api/modules/regional/repository"
)

func init() {

	formatter := &log.TextFormatter{
		ForceColors:   true,  // Enable colors in log output (if supported by the terminal)
		DisableColors: false, // Disable colors in log output
		FullTimestamp: true,  // Include timestamp in log output
	}

	log.SetFormatter(formatter)

}

type Service struct {
	UserHandler    *handlerUser.UserHandler
	LibHandler     *handlerLib.LibHandler
	AntreanHandler *handlerAntrean.AntreanHandler
	SoapHandler    *handlerSoap.SoapHandler
	RegHandler     *handlerReg.RegionalHandler
	RMEHandler     *handlerRME.RMEHandler
}

//	@title			Hospital Manajemen System API
//	@version		1.0
//	@description	Documentasi API Dari Hospital Manajemen System yang diakses oleh mobile ataupun IPAD
//	@termsOfService	http://swagger.io/terms/

//	@contact.name	Vincentcore IT Consultant
//	@contact.url	http://www.swagger.io/support
//	@contact.email	vincentpmk@gmail.com

//	@license.name	Apache 2.0
//	@license.url	http://www.apache.org/licenses/LICENSE-2.0.html

//	@host		localhost:6060
//	@BasePath	/api/v1

// @externalDocs.description	OpenAPI
// @externalDocs.url			https://swagger.io/resources/open-api/
func main() {

	err := godotenv.Load(".env")

	if err != nil {
		log.Println(".env is not loaded properly")
		os.Exit(1)
	}

	db := config.InitMysqlDB()

	// NOTE
	// REPOSITORY
	repoUser := repositoryUser.NewUserRepository(db)
	repoLib := repositoryLib.NewLibRepository(db)
	repoAntrean := repositoryAntrean.NewLibRepository(db)
	repoSoap := repositorySoap.NewSoapRepository(db)
	repoReg := repoReg.NewRegionalRepository(db)
	repoRME := repositoryRME.NewRMERepository(db)

	// MAPPER
	um := userMapper.NewUserMapperImple()
	lm := libMapper.NewLibMapperImple()
	sm := soapMapper.NewSoapMapperImple()

	// USECASE
	uu := userUseCase.NewUserUseCase(repoUser)
	su := soapUseCase.NewAntreanUseCase(repoSoap, sm)
	ua := antreanUseCase.NewAntreanUseCase(repoAntrean)
	lu := libUseCase.NewLibUseCase(repoLib)

	// HANDLER
	userHandler := handlerUser.UserHandler{UserUseCase: uu, UserMapperImpl: um, UserRepository: repoUser}
	libHandler := handlerLib.LibHandler{LibUseCase: lu, LibRepository: repoLib, LibMapper: lm}
	antreanHandler := handlerAntrean.AntreanHandler{AntreanUseCase: ua, AntreanRepository: repoAntrean}
	soapHandler := handlerSoap.SoapHandler{SoapUseCase: su, SoapRepository: repoSoap, SoapMapper: sm}
	regionalHandler := handlerReg.RegionalHandler{RegionalRepo: repoReg}
	rmeHandler := handlerRME.RMEHandler{RMERepository: repoRME}

	service := &Service{
		UserHandler:    &userHandler,
		LibHandler:     &libHandler,
		AntreanHandler: &antreanHandler,
		SoapHandler:    &soapHandler,
		RegHandler:     &regionalHandler,
		RMEHandler:     &rmeHandler,
	}

	service.RoutingAndListen()
}
