package main

import (
	"absensi_api/pkg/config"
	"absensi_api/pkg/logs"
	"fmt"
	"os"
	"runtime"

	mapperAcct "absensi_api/modules/accouting/mapper"
	handlerAntrian "absensi_api/modules/antrean/handler"
	mapperAntrian "absensi_api/modules/antrean/mapper"
	repositoryAntrian "absensi_api/modules/antrean/repository"
	antrianUseCase "absensi_api/modules/antrean/usecase"
	handlerDokter "absensi_api/modules/dokter/handler"
	repositoryDokter "absensi_api/modules/dokter/repository"
	handlerFarmasi "absensi_api/modules/farmasi/handler"
	mapperFarmasi "absensi_api/modules/farmasi/mapper"
	repoFarmasi "absensi_api/modules/farmasi/repository"
	farmasiUseCase "absensi_api/modules/farmasi/usecase"
	handlerFiles "absensi_api/modules/files/handler"
	handlerObrolan "absensi_api/modules/obrolan/handler"
	repositoryObrolan "absensi_api/modules/obrolan/repository"
	obrolanUseCase "absensi_api/modules/obrolan/usecase"
	handlerPelayanan "absensi_api/modules/pelayanan/handler"
	repositoryPelayanan "absensi_api/modules/pelayanan/repository"
	handlerRegional "absensi_api/modules/regional/handler"
	repositoryRegional "absensi_api/modules/regional/repository"
	handlerUser "absensi_api/modules/user/handler"
	userMapper "absensi_api/modules/user/mapper"
	repositoryUser "absensi_api/modules/user/repository"
	userUseCase "absensi_api/modules/user/usecase"
	handlerVersion "absensi_api/modules/version/handler"
	repositoryVersion "absensi_api/modules/version/repository"

	// ACCT
	handlerAcct "absensi_api/modules/accouting/handler"
	repositoryAcct "absensi_api/modules/accouting/repository"
	usecaseAcct "absensi_api/modules/accouting/usecase"

	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/joho/godotenv"
)

type Service struct {
	UserHandler      *handlerUser.UserHandler
	VersionHandler   *handlerVersion.VersionHandler
	DokterHandler    *handlerDokter.DokterHandler
	PelayananHandler *handlerPelayanan.PelayananHandler
	RegionalHandler  *handlerRegional.RegionalHandler
	AntrianHandler   *handlerAntrian.AntrianHandler
	ObrolanHandler   *handlerObrolan.ObrolanHandler
	FarmasiHandler   *handlerFarmasi.FarmasiHandler
	AcctHandler      *handlerAcct.ActHandler
	FilesHandler     *handlerFiles.FileHandler
}

func RunApplication() {
	runtime.GOMAXPROCS(5)

	logging := logs.NewLogger()
	err := godotenv.Load(".env")

	if err != nil {
		fmt.Println(".env is not loaded properly")
		os.Exit(1)
	}

	db := config.InitMysqlDB()
	store := session.NewStore()

	repoUser := repositoryUser.NewUserRepository(db, logging)
	repoVersion := repositoryVersion.NewVersionRepository(db)
	repoDokter := repositoryDokter.NewDokterRepository(db)
	repoPelayanan := repositoryPelayanan.NewPelayananRepository(db)
	repoRegional := repositoryRegional.NewRegionalRepository(db)
	repoAntrian := repositoryAntrian.NewAntrianRepository(db)
	repoObrolan := repositoryObrolan.ObrolanRepository(db)
	repoFarmasi := repoFarmasi.NewFarmasiRepository(db)
	repoAcct := repositoryAcct.NewAcctRepository(db)

	// MAPPER
	um := userMapper.NewUserMapperImple()
	mapperAntrian := mapperAntrian.NewAntrianMapperImpl()
	mapperFarmasi := mapperFarmasi.NewAntrianMapperImpl()
	mapperAcct := mapperAcct.NewAccountingMapperImple()

	// USECASE
	uu := userUseCase.NewUserUseCase(repoUser)
	au := antrianUseCase.NewAntrianUseCase(repoAntrian, mapperAntrian)
	ou := obrolanUseCase.NewObrolanUseCase(repoObrolan)
	fu := farmasiUseCase.FarmasiUseCase(repoFarmasi, mapperFarmasi)
	ua := usecaseAcct.NewAcctUseCase(repoAcct)

	// HANDLER
	userHandler := handlerUser.UserHandler{UserUseCase: uu, UserMapperImpl: um, UserRepository: repoUser, Logging: logging}
	versionHandler := handlerVersion.VersionHandler{VersionRepo: repoVersion, Logging: logging}
	obrolanHandler := handlerObrolan.ObrolanHandler{ObrolanRepository: repoObrolan, OborolanUseCase: ou, UserRepository: repoUser, Logging: logging}
	dokterHandler := handlerDokter.DokterHandler{DokterRepo: repoDokter, Logging: logging}
	pelayananHandler := handlerPelayanan.PelayananHandler{PelayananRepo: repoPelayanan, UserRepository: repoUser, Logging: logging}
	regionalHandler := handlerRegional.RegionalHandler{RegionalRepo: repoRegional, Logging: logging}
	antrianHandler := handlerAntrian.AntrianHandler{AntrianUseCase: au, AntrianRepository: repoAntrian, IAntrianMapper: mapperAntrian, Logging: logging}
	farmasiHandler := handlerFarmasi.FarmasiHandler{FarmasiUseCase: fu, FarmasiRepository: repoFarmasi, IFarmasiMapper: mapperFarmasi, Logging: logging}
	acctHandler := handlerAcct.ActHandler{AcctUseCase: ua, AcctRepository: repoAcct, Logging: logging, MapperAcct: mapperAcct}
	fileHandler := handlerFiles.FileHandler{Logging: logging}

	service := &Service{
		UserHandler:      &userHandler,
		VersionHandler:   &versionHandler,
		DokterHandler:    &dokterHandler,
		PelayananHandler: &pelayananHandler,
		RegionalHandler:  &regionalHandler,
		AntrianHandler:   &antrianHandler,
		ObrolanHandler:   &obrolanHandler,
		FarmasiHandler:   &farmasiHandler,
		AcctHandler:      &acctHandler,
		FilesHandler:     &fileHandler,
	}

	service.RoutingFiberAndListen(logging, store)
}
