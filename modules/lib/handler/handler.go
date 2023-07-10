package handler

import (
	"absensi_api/helper"
	"absensi_api/modules/lib/dto"
	"absensi_api/modules/lib/entity"
	"strconv"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type LibHandler struct {
	LibUseCase    entity.LibUseCase
	LibRepository entity.LibRepository
	LibMapper     entity.ILibMapper
}

func (dh *LibHandler) GeneratePdf(c *gin.Context) {

	// Load the .jrxml file
	// jrxmlFile := "path/report/report.jrxml"

	// // Read the .jrxml file content
	// content, err := ioutil.ReadFile(jrxmlFile)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read .jrxml file"})
	// 	return
	// }

	// // Create a new PDF writer
	// pdfWriter := model.NewPdfWriter()

	// // Load the .jrxml content into a PDF reader
	// // model.NewPdfReaderFromFile(string(content), model.NewReaderOpts())
	// pdfReader, err := model.NewPdfReaderFromBytes(content)
	// model.
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load .jrxml content"})
	// 	return
	// }

	// // Merge the pages from the .jrxml reader into the PDF writer
	// for i := 1; i <= pdfReader.GetNumPages(); i++ {
	// 	page, err := pdfReader.GetPage(i)
	// 	if err != nil {
	// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve page from .jrxml"})
	// 		return
	// 	}
	// 	pdfWriter.AddPage(page)
	// }

	// // Generate the PDF bytes
	// pdfBytes, err := pdfWriter.WriteToBytes()
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate PDF"})
	// 	return
	// }

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", "listDebitur")
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Library
// @Description Medapatkan data data library {title:"kpelayanan","version","kvital-sign","kicd10","debitur","dosis","golongan","procedure"}\n , lib.Version,	[]lib.KVitalSign,[]lib.KICD10,[]lib.KProcedure,[]lib.KFARGolongan,[]lib.KFARDosis,[]lib.KFARGolongan
// @Tags			Library
// @Produce		json
// @Accept			json
// @Param			title		path		string		true	"title"
// @Success		200	 	{object}  []lib.KPelayanan
// @Success		201	 	{object}  []lib.KFARGolongan
// @Success		202	 	{object}  []lib.KFARDosis
// @Router			/lib/:title/ [get]
func (dh *LibHandler) GetLibrary(c *gin.Context) {
	var input dto.GetLibInput

	err := c.ShouldBindUri(&input)
	if err != nil {
		response := helper.APIResponseFailure("Tidak dapat menemukan library", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	switch input.Title {
	case "kpelayanan":
		// TAMPILKAN KPELAYANAN
		listPoli, err := dh.LibRepository.GetKPelayanan(c)

		if err != nil {
			log.Error().Msg(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		if len(listPoli) == 0 {
			log.Info().Msg("Data kosong")
			response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
			c.JSON(http.StatusAccepted, response)
			return
		}

		response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
		log.Info().Msg("OK")
		c.JSON(http.StatusOK, response)
		return
	case "version":
		value, err := dh.LibRepository.GetVersion(c)
		if err != nil {
			log.Error().Msg(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		response := helper.APIResponse("Ok", http.StatusOK, "Ok", value)
		log.Info().Msg("OK")
		c.JSON(http.StatusOK, response)
		return
	case "kvital-sign":
		listPoli, err := dh.LibRepository.GetAllKVitalSign(c)

		if err != nil {
			log.Error().Msg(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		if len(listPoli) == 0 {
			log.Info().Msg("Data kosong")
			response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
			c.JSON(http.StatusAccepted, response)
			return
		}

		response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
		log.Info().Msg("OK")
		c.JSON(http.StatusOK, response)
		return
	case "kicd10":
		listICD, err := dh.LibRepository.GetAllKICD10(c)
		if err != nil {
			log.Error().Msg(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		if len(listICD) == 0 {
			log.Info().Msg("Data kosong")
			response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
			c.JSON(http.StatusAccepted, response)
			return
		}

		response := helper.APIResponse("Ok", http.StatusOK, "Ok", listICD)
		log.Info().Msg("OK")
		c.JSON(http.StatusOK, response)
		return
	case "debitur":
		listDebitur, err := dh.LibRepository.GetGolongan(c)

		if err != nil {
			log.Error().Msg(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		if len(listDebitur) == 0 {
			log.Info().Msg("Data kosong")
			response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
			c.JSON(http.StatusAccepted, response)
			return
		}

		response := helper.APIResponse("Ok", http.StatusOK, "Ok", listDebitur)
		log.Info().Msg("OK")
		c.JSON(http.StatusOK, response)
		return
	case "dosis":
		listJadwalDokter, err := dh.LibRepository.GetDosis(c)
		if err != nil {
			log.Error().Msg(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		if len(listJadwalDokter) == 0 {
			log.Info().Msg("Data kosong")
			response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
			c.JSON(http.StatusAccepted, response)
			return
		}

		response := helper.APIResponse("Ok", http.StatusOK, "Ok", listJadwalDokter)
		log.Info().Msg("OK")
		c.JSON(http.StatusOK, response)
		return
	case "golongan":
		listDebitur, err := dh.LibRepository.GetGolongan(c)

		if err != nil {
			log.Error().Msg(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		if len(listDebitur) == 0 {
			log.Info().Msg("Data kosong")
			response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
			c.JSON(http.StatusAccepted, response)
			return
		}

		response := helper.APIResponse("Ok", http.StatusOK, "Ok", listDebitur)
		log.Info().Msg("OK")
		c.JSON(http.StatusOK, response)
		return
	case "procedure":
		listPoli, err := dh.LibRepository.GetProcedure(c)

		if err != nil {
			log.Error().Msg(err.Error())
			response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
			c.JSON(http.StatusCreated, response)
			return
		}

		if len(listPoli) == 0 {
			log.Info().Msg("Data kosong")
			response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
			c.JSON(http.StatusAccepted, response)
			return
		}

		response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
		log.Info().Msg("OK")
		c.JSON(http.StatusOK, response)
		return

	default:
		response := helper.APIResponseFailure("Data tidak dapat ditemukan", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

}

// WITH PAGINATION
func (dh *LibHandler) GetICD(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	keyword := c.Query("code")
	offset := (page - 1) * limit
	data, err := dh.LibRepository.GetICD10(c, keyword, limit, offset)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("OK", http.StatusOK, "data", data)
	c.JSON(http.StatusOK, response)

}

func (dh *LibHandler) InsertICD(c *gin.Context) {
	// userID := c.MustGet("userID").(string)
}

func (dh *LibHandler) GetBankData(c *gin.Context) {
	var input dto.GetKategoriBankData

	err := c.ShouldBindUri(&input)
	if err != nil {
		response := helper.APIResponseFailure("Data tidak dapat diproses", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	value, err := dh.LibRepository.GetBankData(c, input.Kategori)

	if err != nil {
		response := helper.APIResponseFailure("Tidak dapat menemukan library", http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(value) == 0 {
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", value)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *LibHandler) GetGolongan(c *gin.Context) {
	listDebitur, err := dh.LibRepository.GetGolongan(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listDebitur) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listDebitur)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *LibHandler) GetDebitur(c *gin.Context) {
	listDebitur, err := dh.LibRepository.GetDebitur(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listDebitur) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listDebitur)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Jadwal Pasien
// @Description	Melihat jadwal dokter
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	[]dto.JadwalDokterResult
// @Router			/jadwal-dokter/ [get]
func (dh *LibHandler) GetJadwalDokter(c *gin.Context) {
	listJadwalDokter, err := dh.LibRepository.GetJadwalDokter(c)
	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	if len(listJadwalDokter) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	mapper := dh.LibMapper.ToJadwalDokterMapper(listJadwalDokter)
	m["list"] = mapper

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", m)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *LibHandler) GetDosis(c *gin.Context) {
	listJadwalDokter, err := dh.LibRepository.GetDosis(c)
	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listJadwalDokter) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listJadwalDokter)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Penggunaan Obat
// @Description	Data penggunaan obat
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	[]lib.KFARKomposisi
// @Router			/penggunaan/ [get]
func (dh *LibHandler) Penggunaan(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetKomposisi(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Data Satuan
// @Description	Data master satuan
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	[]lib.KFarSatuan
// @Router			/satuan/ [get]
func (dh *LibHandler) GetSatuan(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetSatuan(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Data Suku
// @Description	Data master suku
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	[]lib.KSuku
// @Router			/suku/ [get]
func (dh *LibHandler) GetSuku(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetSuku(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Get Komposisi
// @Description	Get data Komposisi
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	 []lib.KFARKomposisi
// @Success 500 {object} error
// @Router			/komposisi/ [get]
func (dh *LibHandler) GetKomposisi(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetKomposisi(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Get K Ruang Perawatan
// @Description	Get data KRuang Perawatan
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	 []lib.KRuangPerawatan
// @Success 500 {object} error
// @Router			/getKRuangPerawatan/ [get]
func (dh *LibHandler) GetKRuangPerawat(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetKRuangPerawatan(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Data Ruang Kasus
// @Description	Data master ruang kasus
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	[]lib.KRuangKasus
// @Router			/getRuangKasus/ [get]
func (dh *LibHandler) GetRuangKasus(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetRuangKasus(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *LibHandler) GetProcedure(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetProcedure(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

// @Summary		Data Iventory
// @Description	Data master inventory
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	 []dto.InventoryResult
// @Router			/inventory/ [get]
func (dh LibHandler) GetInventory(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetInventory(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	m := map[string]any{}
	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	mapper := dh.LibMapper.ToInventoryMapper(listPoli)
	m["list"] = mapper

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", m)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *LibHandler) GetAllKPelayanan(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetKPelayanan(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *LibHandler) GetVersion(c *gin.Context) {
	value, err := dh.LibRepository.GetVersion(c)
	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", value)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *LibHandler) GetKVitalSign(c *gin.Context) {
	listPoli, err := dh.LibRepository.GetAllKVitalSign(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listPoli) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listPoli)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}

func (dh *LibHandler) GetKICD10(c *gin.Context) {
	listICD, err := dh.LibRepository.GetAllKICD10(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listICD) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listICD)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)

}

// @Summary		SOAP Pasien
// @Description	User memiliki session dalam masa aktif token user
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Security ApiKeyAuth
// @Security BasicAuth
// @in header
// @name X-Token
// @Success		200		{json}	[]lib.DcpptSoapPasien
// @Router			/soap-pasien/ [get]
func (dh *LibHandler) GetSoapPasien(c *gin.Context) {
	listSoap, err := dh.LibRepository.GetAllSoapPasien(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listSoap) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listSoap)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)

}

// @Summary		Get Kemasan
// @Description	Get data kemasan
// @Tags			SOAP
// @Produce		json
// @Accept			*/*
// @securityDefinitions.apikey ApiKeyAuth
// @Success		200		{object}	 []lib.KFARKemasan
// @Success 500 {object} error
// @Router			/kemasan/ [get]
func (dh *LibHandler) GetKemasan(c *gin.Context) {
	listSoap, err := dh.LibRepository.GetKemasan(c)

	if err != nil {
		log.Error().Msg(err.Error())
		response := helper.APIResponseFailure(err.Error(), http.StatusCreated)
		c.JSON(http.StatusCreated, response)
		return
	}

	if len(listSoap) == 0 {
		log.Info().Msg("Data kosong")
		response := helper.APIResponseFailure("Data kosong", http.StatusAccepted)
		c.JSON(http.StatusAccepted, response)
		return
	}

	response := helper.APIResponse("Ok", http.StatusOK, "Ok", listSoap)
	log.Info().Msg("OK")
	c.JSON(http.StatusOK, response)
}
