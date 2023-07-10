package mapper

import (
	"absensi_api/modules/soap"
	"absensi_api/modules/soap/dto"
	"absensi_api/modules/soap/entity"
	"reflect"
	"strconv"
	"strings"
)

type SoapMapperImpl struct{}

func NewSoapMapperImple() entity.SoapMapper { return &SoapMapperImpl{} }

func (a *SoapMapperImpl) ToSkrining(data soap.DcpptSoapPasien) (value dto.RequestSaveSkrining) {
	return dto.RequestSaveSkrining{
		KodeBagian: data.KdBagian,
		NoReg:      data.Noreg,
		K1:         data.SkriningK1,
		K2:         data.SkriningK2,
		K3:         data.SkriningK3,
		K4:         data.SkriningK4,
		K5:         data.SkriningK5,
		K6:         data.SkriningK6,
		KF1:        data.SkriningF1,
		KF2:        data.SkriningF2,
		KF3:        data.SkriningF3,
		KF4:        data.SkriningF4,
		B1:         data.SkriningB1,
		B2:         data.SkriningB2,
		RJ:         data.SkriningRj,
		IV1:        data.SkriningR1,
		IV2:        data.SkriningR2,
		IV3:        data.SkriningR3,
		IV4:        data.SkriningR4,
	}

}

func (a *SoapMapperImpl) ToPemeriksaanGigi(data soap.DcpptOdontogram) (value soap.AssesPemeriksaanGigi) {
	return soap.AssesPemeriksaanGigi{
		AsesmedKhusPemGigi1:       data.AsesmedKhusPemGigi1,
		AsesmedKhusPemGigi2:       data.AsesmedKhusPemGigi2,
		AsesmedKhusPemGigi3:       data.AsesmedKhusPemGigi3,
		AsesmedKhusPemGigi4:       data.AsesmedKhusPemGigi4,
		AsesmedKhusPemGigi5:       data.AsesmedKhusPemGigi5,
		AsesmedKhusPemGigi5Detail: data.AsesmedKhusPemGigi5Detail,
	}
}

func (a *SoapMapperImpl) ToRiwayat(data soap.DcpptOdontogram) (value soap.AssesRiwayat) {
	return soap.AssesRiwayat{
		AsesmedRwytSkrg:         data.AsesmedRwytSkrg,
		AsesmedRwytDulu:         data.AsesmedRwytDulu,
		AsesmedRwytObat:         data.AsesmedRwytObat,
		AsesmedRwytPenyKlrg:     data.AsesmedRwytPenyKlrg,
		AsesmedRwytAlergi:       data.AsesmedRwytAlergi,
		AsesmedRwytAlergiDetail: data.AsesmedRwytAlergiDetail,
	}
}

func (a *SoapMapperImpl) ToIntraOral(data soap.DcpptOdontogram) (value soap.IntraOral) {
	return soap.IntraOral{
		AsesmedKhusOkAnterior:        data.AsesmedKhusOkAnterior,
		AsesmedKhusOkPosterior:       data.AsesmedKhusOkPosterior,
		AsesmedKhusOkMolar:           data.AsesmedKhusOkMolar,
		AsesmedKhusPalatum:           data.AsesmedKhusPalatum,
		AsesmedKhusTorusP:            data.AsesmedKhusTorusP,
		AsesmedKhusTorusM:            data.AsesmedKhusTorusM,
		AsesmedKhusTorusMDetail:      data.AsesmedKhusTorusMDetail,
		AsesmedKhusSuperTeeth:        data.AsesmedKhusSuperTeeth,
		AsesmedKhusSuperTeethDetail:  data.AsesmedKhusSuperTeethDetail,
		AsesmedKhusDiastema:          data.AsesmedKhusDiastema,
		AsesmedKhusDiastemaDetail:    data.AsesmedKhusDiastemaDetail,
		AsesmedKhusGigiAnomali:       data.AsesmedKhusGigiAnomali,
		AsesmedKhusGigiAnomaliDetail: data.AsesmedKhusGigiAnomaliDetail,
		AsesmedKhusOralLain:          data.AsesmedPenyLain,
	}
}

func (a *SoapMapperImpl) ToDataMedik(data soap.DcpptOdontogram) (value soap.DataMedik) {
	return soap.DataMedik{
		AsesmedGolDarah:          data.AsesmedGolDarah,
		AsesmedTd:                data.AsesmedTd,
		AsesmedTdDetail:          data.AsesmedTdDetail,
		AsesmedPenyJantung:       data.AsesmedPenyJantung,
		AsesmedPenyJantungDetail: data.AsesmedPenyJantungDetail,
		AsesmedDiabet:            data.AsesmedDiabet,
		AsesmedDiabetDetail:      data.AsesmedDiabetDetail,
		AsesmedHaemop:            data.AsesmedHaemop,
		AsesmedHaemopDetail:      data.AsesmedHaemopDetail,
		AsesmedHepat:             data.AsesmedHepat,
		AsesmedHepatDetail:       data.AsesmedHepatDetail,
		AsesmedPenyLain:          data.AsesmedPenyLain,
		AsesmedPenyLainDetail:    data.AsesmedPenyLainDetail,
		AsesmedAlergiObat:        data.AsesmedAlergiObat,
		AsesmedAlergiObatDetail:  data.AsesmedAlergiObatDetail,
		AsesmedAlergiMknan:       data.AsesmedAlergiMknan,
		AsesmedAlergiMknanDetail: data.AsesmedAlergiMknanDetail,
		AsesmedKebiasaanBuruk:    data.AsesmedKebiasaanBuruk,
	}
}

func (a *SoapMapperImpl) ToOdontogramModel(data reflect.Value, tipe reflect.Type) (value []soap.Odontograms) {

	for i := 51; i < data.NumField(); i++ {
		if len(data.Field(i).Interface().(string)) > 1 {

			val := strings.Split(tipe.Field(i).Name, "_")
			tabs := val[1]
			intVar, _ := strconv.Atoi(tabs)

			kets := strings.Split(data.Field(i).Interface().(string), ",")
			ket1 := kets[0]
			ket2 := kets[1]

			value = append(value, soap.Odontograms{
				Number:     intVar,
				Assets:     ket1,
				Keterangan: ket2,
			})
		}
	}

	return value
}
func (a *SoapMapperImpl) ToOdontogramModel2(data reflect.Value, tipe reflect.Type) (value []soap.Odontograms2) {

	for i := 31; i < data.NumField(); i++ {
		if len(data.Field(i).Interface().(string)) > 1 {

			val := strings.Split(tipe.Field(i).Name, "_")
			tabs := val[1]
			intVar, _ := strconv.Atoi(tabs)

			value = append(value, soap.Odontograms2{
				Number:     intVar,
				Keterangan: data.Field(i).Interface().(string),
			})
		}
	}

	return value
}

func (a *SoapMapperImpl) ToKebEdukasi(data reflect.Value) (value []soap.ResAssKebEdukasi) {
	for i := 0; i < 11; i++ {

		if len(data.Field(i).Interface().(string)) > 1 {
			value = append(value, soap.ResAssKebEdukasi{
				Name: data.Field(i).Interface().(string),
			})
		}

	}
	return value
}

func (a *SoapMapperImpl) KebEdukasi(data soap.KebEdukasi) (value dto.KebEdukasiRes) {
	return dto.KebEdukasiRes{
		KebEdu1:        data.AseseduKe1,
		KebEdu2:        data.AseseduKe2,
		KebEdu3:        data.AseseduKe3,
		KebEdu4:        data.AseseduKe4,
		KebEdu5:        data.AseseduKe5,
		KebEdu6:        data.AseseduKe6,
		KebEdu7:        data.AseseduKe7,
		KebEdu8:        data.AseseduKe8,
		KebEdu9:        data.AseseduKe9,
		KebEdu10:       data.AseseduKe10,
		KebEdu11:       data.AseseduKe11,
		KebEdu11Detail: data.AseseduKe11Detail,
	}
}

func (a *SoapMapperImpl) TujuanEdukasi(data soap.KebEdukasi) (value dto.TujuanRes) {
	return dto.TujuanRes{
		Tujuan1: data.AseseduTu1,
		Tujuan2: data.AseseduTu2,
	}
}

func (a *SoapMapperImpl) KemBelajar(data soap.KebEdukasi) (value dto.KempBelajarRes) {
	return dto.KempBelajarRes{
		KempBelajar1: data.AseseduKb1,
		KempBelajar2: data.AseseduKb2,
		KempBelajar3: data.AseseduKb3,
	}
}

func (a *SoapMapperImpl) MotivasiBelajar(data soap.KebEdukasi) (value dto.MotivasiBelajarRes) {
	return dto.MotivasiBelajarRes{
		MotivasiBel1: data.AseseduMb1,
		MotivasiBel2: data.AseseduMb2,
		MotivasiBel3: data.AseseduMb3,
	}
}

func (a *SoapMapperImpl) PilihanPasien(data soap.KebEdukasi) (value dto.PilihanPasienRes) {
	return dto.PilihanPasienRes{
		NilaiPasien1:       data.AseseduNp1,
		NilaiPasien2:       data.AseseduNp2,
		NilaiPasien3:       data.AseseduNp3,
		NilaiPasien4:       data.AseseduNp4,
		NilaiPasien5:       data.AseseduNp5,
		NilaiPasien6:       data.AseseduNp6,
		NilaiPasien6Detail: data.AseseduNp6Detail,
	}
}

func (a *SoapMapperImpl) ToHambatan(data soap.KebEdukasi) (value dto.HabatanPasienRes) {
	return dto.HabatanPasienRes{
		Hambatan1:       data.AseseduHa1,
		Hambatan2:       data.AseseduHa2,
		Hambatan3:       data.AseseduHa3,
		Hambatan4:       data.AseseduHa4,
		Hambatan5:       data.AseseduHa5,
		Hambatan6:       data.AseseduHa6,
		Hambatan7:       data.AseseduHa7,
		Hambatan8:       data.AseseduHa8,
		Hambatan9:       data.AseseduHa9,
		Hambatan9Detail: data.AseseduHa9Detail,
	}
}

func (a *SoapMapperImpl) ToIntervensi(data soap.KebEdukasi) (value dto.IntervensiRes) {
	return dto.IntervensiRes{
		Intervensi1: data.AseseduIn1,
		Intervensi2: data.AseseduIn2,
		Intervensi3: data.AseseduIn3,
		Intervensi4: data.AseseduIn4,
		Intervensi5: data.AseseduIn5,
	}
}

func (a *SoapMapperImpl) ToHasil(data soap.KebEdukasi) (value dto.HasilRes) {
	return dto.HasilRes{
		Hasil1: data.AseseduHasil1,
		Hasil2: data.AseseduHasil2,
	}
}

func (a *SoapMapperImpl) ToAssesRawatJalanPerawat(data soap.AssementRawatJalanPerawat) (value dto.ResponseAssesRawatJalanPerawat) {
	return dto.ResponseAssesRawatJalanPerawat{
		KelUtama:                     data.AseskepKel,
		RiwayatPenyakit:              data.AseskepRwytPnykt,
		RiwayatObat:                  data.AseskepRwytObat,
		RiwayatObatDetail:            data.AseskepRwytObatDetail,
		TekananDarah:                 data.AseskepTd,
		Nadi:                         data.AseskepNadi,
		Suhu:                         data.AseskepSuhu,
		Pernapasan:                   data.AseskepRr,
		BeratBadan:                   data.AseskepBb,
		TinggiBadan:                  data.AseskepTb,
		Fungsional:                   data.AseskepAsesFungsional,
		FungsionalDetail:             data.AseskepAsesFungsionalDetail,
		ResikoJatuh1:                 data.AseskepRj1,
		ResikoJatuh2:                 data.AseskepRj2,
		HasilKajiResikoJatuh:         data.AseskepHslKajiRj,
		HasilKajiResikoJatuhTindakan: data.AseskepHslKajiRjTind,
		Nyeri:                        data.AseskepAsesNyeri,
		Psikologis:                   data.AseskepPsiko,
		PsikologisDetail:             data.AseskepPsikoDetail,
		Pulang1:                      data.AseskepPulang1,
		Pulang1Detail:                data.AseskepPulang1Detail,
		Pulang2:                      data.AseskepPulang2,
		Pulang2Detail:                data.AseskepPulang2Detail,
		Pulang3:                      data.AseskepPulang3,
		Pulang3Detail:                data.AseskepPulang3Detail,
		MasalahKeperawatan:           data.AseskepMslhKprwtan,
		RencanaKeperawatan:           data.AseskepRencKprwtan,
	}
}
