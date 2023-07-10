package usecase

import (
	"absensi_api/modules/soap"
	"absensi_api/modules/soap/dto"
	"absensi_api/modules/soap/entity"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/rs/zerolog/log"
)

type soapUseCase struct {
	soapRepository entity.SoapRepository
	soapMapper     entity.SoapMapper
}

func NewAntreanUseCase(ur entity.SoapRepository, sm entity.SoapMapper) entity.SoapUseCase {
	return &soapUseCase{
		soapRepository: ur,
		soapMapper:     sm,
	}
}

func (su *soapUseCase) PublishImageOdontogram(ctx context.Context, req dto.RequestSavePublishOdontogram, imgFile string) (res soap.DcpptOdontogram, err error) {

	soap, err := su.soapRepository.SearchDcpptSoapPasien(ctx, req.NoReg)
	if err != nil || soap.Noreg == "" {
		res, errs := su.soapRepository.InsertImageOdontogram(ctx, req, imgFile)
		if errs != nil {
			log.Info().Msg(err.Error())
			return res, errs
		}

		return res, nil
	} else {
		data, err := su.soapRepository.UpdateImageOdontogram(ctx, req, imgFile)
		if err != nil {
			log.Info().Msg(err.Error())
			return res, err
		}
		return data, nil
	}

}

func (su *soapUseCase) SaveAssesRawatJalanDokter(ctx context.Context, userID string, req dto.RequestSaveAssementRawatJalanDokter) (data soap.DcpptOdontogram, err error) {
	// CARI APAKAH SUDAH ADA DATA SEBELUMNYA ?
	soap, err := su.soapRepository.SearchDcpptSoapPasien(ctx, req.NoReg)
	if err != nil || soap.Noreg == "" {
		// SIMPAN DATA YANG BARU
		fmt.Println("INSERT SOAP PASIEN")
		value, err := su.soapRepository.InsertAssesRawatJalanDokter(ctx, userID, req)
		if err != nil {
			message := fmt.Sprintf("Error %s, Data gagal disimpan", err.Error())
			return value, errors.New(message)
		}
		return value, err
	} else {
		// UPDATE DATA DENGAN
		// YANG SUDAH ADA
		log.Info().Msg("UPDATE ASESMEN RAWAT JALAN DOKTER")
		request, _ := json.Marshal(req)
		log.Info().Msg(string(request))
		save, errs := su.soapRepository.UpdateAssesRawatJalanDokter(ctx, req)

		if errs != nil {
			message := fmt.Sprintf("Error %s, Data gagal disimpan", err.Error())
			return save, errors.New(message)
		}

		return save, nil
	}

}

func (su *soapUseCase) GetAssessRawatJalan(ctx context.Context, noRm string) (res map[string]interface{}, err error) {
	// GET DATA ODONTOGRAM
	data, err := su.soapRepository.GetRecordOdontogram(ctx, noRm)

	m := map[string]any{}
	if err != nil {
		log.Error().Msg(err.Error())
		return res, errors.New(err.Error())
	}
	values := reflect.ValueOf(data)
	typesOf := values.Type()

	// TANGKAP ODONTOGRAM
	pemGigi := su.soapMapper.ToPemeriksaanGigi(data)
	odont := su.soapMapper.ToOdontogramModel(values, typesOf)
	riwayat := su.soapMapper.ToRiwayat(data)
	dataMedik := su.soapMapper.ToDataMedik(data)
	dataOral := su.soapMapper.ToIntraOral(data)

	for i := 0; i < values.NumField(); i++ {
		fmt.Println(values)
	}

	// fmt.Println(values.NumField())
	m["pelayanan"] = data.AsesmedJenpel
	m["kelUtama"] = data.AsesmedKeluhUtama
	m["riwayat"] = riwayat
	m["pemeriksaanGigi"] = pemGigi
	m["dataMedik"] = dataMedik
	m["intraOral"] = dataOral

	if odont != nil {
		m["odontogram"] = odont
	}

	if odont == nil {
		m["odontogram"] = []any{}
	}

	return m, nil
}

func (su *soapUseCase) DeleteOdontogram(ctx context.Context, req dto.RequestDeleteOdontogram) (err error) {
	_, errs := su.soapRepository.DeleteOdontogram(ctx, req)

	if err != nil {
		return errs
	}
	return nil
}

func (su *soapUseCase) SaveAssementRawatJalanPerawat(ctx context.Context, req dto.RequestSaveAssementRawatJalanPerawat) (res soap.AssementRawatJalanPerawat, err error) {

	// CARI APAKAH SUDAH ADA DATA SEBELUMNYA ?
	soap, err := su.soapRepository.SearchDcpptSoapPasien(ctx, req.NoReg)

	if err != nil || soap.Noreg == "" {
		// SIMPAN DATA YANG BARU
		log.Info().Msg("INSERT ASESMEN RAWAT JALAN PERAWAT")
		request, _ := json.Marshal(req)
		log.Info().Msg(string(request))
		repos, ersr := su.soapRepository.InsertDcpptSoapPasien(ctx, req)
		if ersr != nil {
			message := fmt.Sprintf("Error %s, Data gagal disimpan", err.Error())
			return res, errors.New(message)
		}
		return repos, err
	}

	// UPDATE DATA RAWAT JALAN PERAWAT
	repo, ersr := su.soapRepository.UpdateDcpptSoapPasien(ctx, req)
	log.Info().Msg("UPDATE ASESMEN RAWAT JALAN PERAWAT")
	log.Info().Msg("Request Data")
	data, _ := json.Marshal(req)
	log.Info().Msg(string(data))
	if ersr != nil {
		message := fmt.Sprintf("Error %s, Data gagal disimpan", err.Error())
		return repo, errors.New(message)
	}

	return repo, nil
}

func (su *soapUseCase) InsertOdontogram(ctx context.Context, reg dto.RequestSaveOdontogram) (err error) {

	_, errs := su.soapRepository.UpdateOdontogram(ctx, reg)

	if err != nil {
		return errs
	}

	return nil

}

func (su *soapUseCase) GetKebutuhanEdukasi(ctx context.Context, noreg string) (res map[string]interface{}, err error) {
	data, errs := su.soapRepository.GetKebutuhanEdukasi(ctx, noreg)

	if err != nil {
		return res, errs
	}

	m := map[string]any{}

	mapper := su.soapMapper.KebEdukasi(data)
	tujuan := su.soapMapper.TujuanEdukasi(data)
	kemBelajar := su.soapMapper.KemBelajar(data)
	motBelajar := su.soapMapper.MotivasiBelajar(data)
	nilaiPasien := su.soapMapper.PilihanPasien(data)
	hambatan := su.soapMapper.ToHambatan(data)
	intervensi := su.soapMapper.ToIntervensi(data)
	hasil := su.soapMapper.ToHasil(data)

	m["edukasi"] = mapper
	m["tujuan"] = tujuan
	m["kemampuanBelajar"] = kemBelajar
	m["motivasiBelajar"] = motBelajar
	m["nilaiPasien"] = nilaiPasien
	m["hambatan"] = hambatan
	m["intervensi"] = intervensi
	m["rencanaEdukasi"] = data.AseseduRencanaEdukasi
	m["aseseduTgl"] = data.AseseduTgl.Format("2006-01-02")
	m["aseseduJam"] = data.AseseduJam
	m["aseseduUser"] = data.AseseduUser
	m["hasil"] = hasil

	return m, nil

}
