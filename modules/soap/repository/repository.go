package repository

import (
	"absensi_api/modules/soap"
	"absensi_api/modules/soap/dto"
	"absensi_api/modules/soap/entity"
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type soapRepository struct {
	DB *gorm.DB
}

func NewSoapRepository(db *gorm.DB) entity.SoapRepository {
	return &soapRepository{
		DB: db,
	}
}

func (sr *soapRepository) InsertOndontogram(ctx context.Context, req dto.InsertOdontogram) (res soap.Odontograms, err error) {
	data := soap.Odontograms{
		Number: req.Number, Keterangan: req.Keterangan,
	}

	result := sr.DB.Create(&data)

	if result.Error != nil {
		return data, err
	}

	return data, nil
}

func (sr *soapRepository) UpdateAssesRawatJalanDokter(ctx context.Context, req dto.RequestSaveAssementRawatJalanDokter) (res soap.DcpptOdontogram, err error) {
	query := `UPDATE vicore_rme.dcppt_soap_pasien SET asesmed_jenpel=?, asesmed_keluh_utama=?, asesmed_rwyt_skrg=?,
	asesmed_rwyt_dulu=?, asesmed_rwyt_obat=?, asesmed_rwyt_peny_klrg=?, asesmed_rwyt_alergi=?, asesmed_rwyt_alergi_detail=?, asesmed_khus_pem_gigi1=?,
	asesmed_khus_pem_gigi2=?, asesmed_khus_pem_gigi3=?, asesmed_khus_pem_gigi4=?, asesmed_khus_pem_gigi5=?, asesmed_khus_pem_gigi5_detail=?, asesmed_gol_darah=?,
	asesmed_td=?, asesmed_td_detail=?, asesmed_peny_jantung=?, asesmed_peny_jantung_detail=?, asesmed_diabet=?, asesmed_diabet_detail=?, asesmed_haemop=?,
	asesmed_haemop_detail=?, asesmed_hepat=?, asesmed_hepat_detail=?, asesmed_peny_lain=?, asesmed_peny_lain_detail=?, asesmed_alergi_obat=?, asesmed_alergi_obat_detail=?, 
	asesmed_alergi_mknan=?, asesmed_alergi_mknan_detail=?, asesmed_kebiasaan_buruk=?, asesmed_khus_ok_anterior=?, asesmed_khus_ok_posterior=?, asesmed_khus_ok_molar=?, 
	asesmed_khus_palatum=?, asesmed_khus_torus_P=?, asesmed_khus_torus_M=?, asesmed_khus_torus_M_detail=?, asesmed_khus_super_teeth=?, asesmed_khus_super_teeth_detail=?, 
	asesmed_khus_diastema=?, asesmed_khus_diastema_detail=?, asesmed_khus_gigi_anomali=?, asesmed_khus_gigi_anomali_detail=?, asesmed_khus_oral_lain=?
	WHERE noreg=?;`

	result := sr.DB.WithContext(ctx).Raw(query, req.Pelayanan, req.KeluhanUtama, req.AsesmedRwytSkrg, req.AsesmedRwytDulu,
		req.AssesRiwayat.AsesmedRwytObat, req.AssesRiwayat.AsesmedRwytPenyKlrg, req.AssesRiwayat.AsesmedRwytAlergi, req.AssesRiwayat.AsesmedRwytAlergiDetail,
		req.AsesmedKhusPemGigi1, req.AsesmedKhusPemGigi2, req.AsesmedKhusPemGigi3, req.AsesmedKhusPemGigi4, req.AsesmedKhusPemGigi5, req.AsesmedKhusPemGigi5Detail,
		req.AsesmedGolDarah, req.AsesmedTd, req.AsesmedTdDetail, req.AsesmedPenyJantung, req.AsesmedPenyJantungDetail, req.AsesmedDiabet, req.AsesmedDiabetDetail, req.AsesmedHaemop, req.AsesmedHaemopDetail, req.AsesmedHepat, req.AsesmedHepatDetail, req.AsesmedPenyLain, req.AsesmedPenyLainDetail, req.AsesmedAlergiObat, req.AsesmedAlergiObatDetail,
		req.AsesmedAlergiMknan, req.AsesmedAlergiMknanDetail, req.AsesmedKebiasaanBuruk, req.AsesmedKhusOkAnterior, req.AsesmedKhusOkPosterior, req.AsesmedKhusOkMolar, req.AsesmedKhusPalatum,
		req.AsesmedKhusTorusP, req.AsesmedKhusTorusM, req.AsesmedKhusTorusMDetail, req.AsesmedKhusSuperTeeth, req.AsesmedKhusSuperTeethDetail,
		req.AsesmedKhusDiastema, req.AsesmedDiabetDetail, req.AsesmedKhusGigiAnomali, req.AsesmedKhusGigiAnomaliDetail, req.AsesmedKhusOralLain,
		req.NoReg).Scan(&res)

	if result.Error != nil {
		return res, errors.New(err.Error())
	}

	return res, nil
}

func (sr *soapRepository) InsertAssesRawatJalanDokter(ctx context.Context, userID string, req dto.RequestSaveAssementRawatJalanDokter) (res soap.DcpptOdontogram, err error) {
	data := soap.DcpptOdontogram{
		InsertDttm:                   time.Now(),
		InsertUserID:                 userID,
		KdBagian:                     req.KdBagian,
		Noreg:                        req.NoReg,
		AsesmedJenpel:                req.Pelayanan,
		AsesmedKeluhUtama:            req.KeluhanUtama,
		AsesmedRwytSkrg:              req.AssesRiwayat.AsesmedRwytSkrg,
		AsesmedRwytDulu:              req.AssesRiwayat.AsesmedRwytDulu,
		AsesmedRwytObat:              req.AssesRiwayat.AsesmedRwytObat,
		AsesmedRwytPenyKlrg:          req.AssesRiwayat.AsesmedRwytPenyKlrg,
		AsesmedRwytAlergi:            req.AssesRiwayat.AsesmedRwytAlergi,
		AsesmedRwytAlergiDetail:      req.AssesRiwayat.AsesmedRwytAlergiDetail,
		AsesmedKhusPemGigi1:          req.AssesPemeriksaanGigi.AsesmedKhusPemGigi1,
		AsesmedKhusPemGigi2:          req.AssesPemeriksaanGigi.AsesmedKhusPemGigi2,
		AsesmedKhusPemGigi3:          req.AssesPemeriksaanGigi.AsesmedKhusPemGigi3,
		AsesmedKhusPemGigi4:          req.AssesPemeriksaanGigi.AsesmedKhusPemGigi4,
		AsesmedKhusPemGigi5:          req.AssesPemeriksaanGigi.AsesmedKhusPemGigi5,
		AsesmedKhusPemGigi5Detail:    req.AssesPemeriksaanGigi.AsesmedKhusPemGigi5Detail,
		AsesmedGolDarah:              req.AsesmedGolDarah,
		AsesmedTd:                    req.AsesmedTd,
		AsesmedTdDetail:              req.AsesmedTdDetail,
		AsesmedPenyJantung:           req.AsesmedPenyJantung,
		AsesmedPenyJantungDetail:     req.AsesmedPenyJantungDetail,
		AsesmedDiabet:                req.AsesmedDiabet,
		AsesmedDiabetDetail:          req.AsesmedDiabetDetail,
		AsesmedHaemop:                req.AsesmedHaemop,
		AsesmedHaemopDetail:          req.AsesmedAlergiMknanDetail,
		AsesmedHepat:                 req.AsesmedHepat,
		AsesmedHepatDetail:           req.AsesmedHepatDetail,
		AsesmedPenyLain:              req.AsesmedPenyLain,
		AsesmedPenyLainDetail:        req.AsesmedPenyLainDetail,
		AsesmedAlergiObat:            req.AsesmedAlergiObat,
		AsesmedAlergiObatDetail:      req.AsesmedAlergiObatDetail,
		AsesmedAlergiMknan:           req.AsesmedAlergiMknan,
		AsesmedAlergiMknanDetail:     req.AsesmedAlergiMknanDetail,
		AsesmedKebiasaanBuruk:        req.AsesmedKebiasaanBuruk,
		AsesmedKhusOkAnterior:        req.AsesmedKhusOkAnterior,
		AsesmedKhusOkPosterior:       req.AsesmedKhusOkPosterior,
		AsesmedKhusOkMolar:           req.AsesmedKhusOkMolar,
		AsesmedKhusPalatum:           req.AsesmedKhusPalatum,
		AsesmedKhusTorusP:            req.AsesmedKhusTorusP,
		AsesmedKhusTorusM:            req.AsesmedKhusTorusM,
		AsesmedKhusTorusMDetail:      req.AsesmedKhusTorusMDetail,
		AsesmedKhusSuperTeeth:        req.AsesmedKhusSuperTeeth,
		AsesmedKhusSuperTeethDetail:  req.AsesmedKhusSuperTeethDetail,
		AsesmedKhusDiastema:          req.AsesmedKhusDiastema,
		AsesmedKhusDiastemaDetail:    req.AsesmedKhusDiastemaDetail,
		AsesmedKhusGigiAnomali:       req.AsesmedKhusGigiAnomali,
		AsesmedKhusGigiAnomaliDetail: req.AsesmedKhusGigiAnomaliDetail,
		AsesmedKhusOralLain:          req.AsesmedKhusOralLain,
	}

	result := sr.DB.Create(&data)

	if result.Error != nil {
		return data, err
	}
	return data, nil
}

func (sr *soapRepository) InsertImageOdontogram(ctx context.Context, req dto.RequestSavePublishOdontogram, imgFile string) (res soap.DcpptOdontogram, err error) {
	data := soap.DcpptOdontogram{
		InsertDttm: time.Now(), KdBagian: req.KdBagian, Noreg: req.NoReg, AsesmedKhusGigiOdontPng: imgFile,
	}

	result := sr.DB.Create(&data)

	if result.Error != nil {
		return data, err
	}

	return data, nil
}

func (sr *soapRepository) UpdateImageOdontogram(ctx context.Context, req dto.RequestSavePublishOdontogram, imgFile string) (res soap.DcpptOdontogram, err error) {
	query := `UPDATE vicore_rme.dcppt_soap_pasien  SET asesmed_khus_gigi_odont_png=? WHERE noreg=?;`

	result := sr.DB.WithContext(ctx).Raw(query, imgFile, req.NoReg).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data gagal diupdate", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) GetRecordOdontogram(ctx context.Context, noReg string) (res soap.DcpptOdontogram, err error) {
	results := sr.DB.Where("noreg=?", noReg).Find(&res)
	if results.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) GetOdontogram(ctx context.Context, noReg string) (res []soap.Odontograms, err error) {
	results := sr.DB.Where("noreg=?", noReg).Find(&res)
	if results.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) SearchDcpptSoapPasien(ctx context.Context, noReg string) (res soap.DcpptSoap, err error) {
	results := sr.DB.Where("noreg=?", noReg).Find(&res)

	if results.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) UpdateDcpptSoapPasien(ctx context.Context, req dto.RequestSaveAssementRawatJalanPerawat) (res soap.AssementRawatJalanPerawat, err error) {
	query := `UPDATE vicore_rme.dcppt_soap_pasien SET aseskep_kel=?, aseskep_rwyt_pnykt=?, aseskep_rwyt_obat=?, aseskep_rwyt_obat_detail=?, 
	aseskep_td=?, aseskep_nadi=?, aseskep_suhu=?, aseskep_rr=?, aseskep_bb=?, aseskep_tb=?, aseskep_ases_fungsional=?,
	aseskep_ases_fungsional_detail=?, aseskep_rj1=?, aseskep_rj2=?, aseskep_hsl_kaji_rj=?, aseskep_hsl_kaji_rj_tind=?,
	aseskep_ases_nyeri=?, aseskep_psiko=?, aseskep_psiko_detail=?, aseskep_pulang1=?, aseskep_pulang1_detail=?,
	aseskep_pulang2=?, aseskep_pulang2_detail=?, aseskep_pulang3=?, aseskep_pulang3_detail=?, aseskep_mslh_kprwtan=?, 
	aseskep_renc_kprwtan=? WHERE noreg=?;`

	result := sr.DB.WithContext(ctx).Raw(query, req.KelUtama, req.RiwayatPenyakit, req.RiwayatObat, req.RiwayatObatDetail,
		req.TekananDarah, req.Nadi, req.Suhu, req.Pernapasan, req.BeratBadan, req.TinggiBadan, req.Fungsional,
		req.FungsionalDetail, req.AseskepRj1, req.AseskepRj2, req.AseskepHasilKajiRj, req.AseskepHslKajiRjTind,
		req.AseskepNyeri, req.Psikologis, req.PsikologisDetail, req.AseskepPulang1, req.AseskepPulang1Detail,
		req.AseskepPulang2, req.AseskepPulang2Detail, req.AseskepPulang3, req.AseskepPulang3Detail, req.MasalahKeperawatan,
		req.RencanaKeperawatan, req.NoReg).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) InsertDcpptSoapPasien(ctx context.Context, req dto.RequestSaveAssementRawatJalanPerawat) (res soap.AssementRawatJalanPerawat, err error) {
	data := soap.AssementRawatJalanPerawat{
		InsertDttm: time.Now(),
		AseskepKel: req.KelUtama, AseskepRwytPnykt: req.RiwayatPenyakit,
		AseskepTd: req.TekananDarah, AseskepNadi: req.Nadi, AseskepSuhu: req.Suhu, AseskepRr: req.Pernapasan,
		AseskepBb: req.BeratBadan, AseskepTb: req.TinggiBadan, AseskepAsesFungsional: req.Fungsional,
		AseskepMslhKprwtan: req.MasalahKeperawatan, AseskepRencKprwtan: req.RencanaKeperawatan, Noreg: req.NoReg, KdBagian: req.KodeBagian,
	}

	result := sr.DB.Create(&data)

	if result.Error != nil {
		return data, err
	}

	return data, nil

}

func (sr *soapRepository) SaveAnatomi(ctx context.Context, req dto.RequestSaveAnatomi, urlImage string, dpjp string) (res soap.Anatomi, err error) {
	anatomi := soap.Anatomi{Norm: req.Norm, Nama: req.Nama, Keterangan: req.Keterangan, UrlImage: urlImage, Dpjp: dpjp}
	result := sr.DB.Create(&anatomi)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data gagal disimpan", err.Error())
		return res, errors.New(message)
	}

	return anatomi, nil
}

func (sr *soapRepository) SaveSkrining(ctx context.Context, req dto.RequestSaveSkrining) (res soap.DcpptSoapPasien, err error) {
	skrining := soap.DcpptSoapPasien{InsertDttm: time.Now(), Noreg: req.NoReg, KdBagian: req.KodeBagian, SkriningK1: req.K1, SkriningK2: req.K2,
		SkriningK3: req.K3, SkriningK4: req.K4, SkriningK5: req.K5, SkriningK6: req.K6, SkriningF1: req.KF1, SkriningF2: req.KF2, SkriningF3: req.KF3,
		SkriningF4: req.KF4, SkriningB1: req.B1, SkriningB2: req.B2, SkriningRj: req.RJ, SkriningR1: req.IV1, SkriningR2: req.IV2, SkriningR3: req.IV3,
		SkriningR4: req.IV4, SkriningTgl: time.Now(), AseskepTgl: time.Now(),
	}

	result := sr.DB.Create(&skrining)

	if result.Error != nil {

		message := fmt.Sprintf("Error %s, Data gagal disimpan", err.Error())
		return skrining, errors.New(message)
	}

	return skrining, nil
}

func (sr *soapRepository) UpdateSkrining(ctx context.Context, req dto.RequestSaveSkrining) (res soap.DcpptSoapPasien, err error) {

	query := `UPDATE vicore_rme.dcppt_soap_pasien  SET skrining_k1=?, skrining_k2=?, skrining_k3=?,   skrining_k4=? , skrining_k5=? ,
	skrining_k6=?, skrining_f1=?, skrining_f2=?, skrining_f3=?, skrining_f4=?, skrining_b1=?, skrining_b2=?, skrining_rj=?, skrining_r1=?,
	skrining_r2=?, skrining_r3=?, skrining_r4=?, skrining_user=?,  skrining_jam=? WHERE noreg=?;`

	result := sr.DB.WithContext(ctx).Raw(query, req.K1, req.K2, req.K3, req.K4, req.K5, req.K6, req.KF1, req.KF2, req.KF3, req.KF4, req.B1, req.B2, req.RJ,
		req.IV1, req.IV2, req.IV3, req.IV4, req.User, req.Jam, req.NoReg).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data gagal diupdate", err.Error())
		return res, errors.New(message)
	}

	return res, nil

}

func (sr *soapRepository) GetSkrining(ctx context.Context, noreg string) (res soap.DcpptSoapPasien, err error) {
	results := sr.DB.Where("noreg=?", noreg).Find(&res)

	if results.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) GetKebutuhanEdukasi(ctx context.Context, noReg string) (res soap.KebEdukasi, err error) {
	results := sr.DB.Where("noreg=?", noReg).Find(&res)

	if results.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	fmt.Println(res)

	return res, nil

}

func (sr *soapRepository) GetAssementRawatJalanPerawat(ctx context.Context, noReg string) (res soap.AssementRawatJalanPerawat, err error) {
	results := sr.DB.Where("noreg=?", noReg).Find(&res)

	if results.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) DeleteOdontogram(ctx context.Context, req dto.RequestDeleteOdontogram) (res soap.DcpptSoapPasien, err error) {
	value := "asesmed_khus_odont_" + req.NoGigi

	query := `UPDATE vicore_rme.dcppt_soap_pasien  SET ` + value + ` =""  WHERE noreg=?;`
	result := sr.DB.WithContext(ctx).Raw(query, req.NoReg).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data gagal diubah", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) UpdateOdontogram(ctx context.Context, req dto.RequestSaveOdontogram) (res soap.DcpptSoapPasien, err error) {

	value := "asesmed_khus_odont_" + req.NoGigi

	query := `UPDATE vicore_rme.dcppt_soap_pasien  SET ` + value + ` =?  WHERE noreg=?;`
	result := sr.DB.WithContext(ctx).Raw(query, req.Keterangan, req.NoReg).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data gagal diubah", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) InsertOdontogram(ctx context.Context, req dto.RequestSaveOdontogram) (err error) {
	return nil
}

func (sr *soapRepository) SaveAssesKebEdukasi(ctx context.Context, req dto.ReqKebEdukasi) (res soap.KebEdukasi, err error) {
	query := `UPDATE vicore_rme.dcppt_soap_pasien  SET asesedu_ke1=? , asesedu_ke2=?,
				asesedu_ke3=?, asesedu_ke4=?, asesedu_ke5=?, asesedu_ke6=?, asesedu_ke7=?, asesedu_ke8=?,
				asesedu_ke9=?, asesedu_ke10=?, asesedu_ke11=?, asesedu_ke11_detail=?, asesedu_tu1=?, asesedu_tu2=?,
				asesedu_kb1=?, asesedu_kb2=?, asesedu_kb3=?, asesedu_mb1=?,asesedu_mb2=?, asesedu_mb3=?, asesedu_np1=?,
				asesedu_np2=?, asesedu_np3=?, asesedu_np4=?, asesedu_np5=?, asesedu_np6=?, asesedu_np6_detail=?,
				asesedu_ha1=?, asesedu_ha2=?, asesedu_ha3=?, asesedu_ha4=?, asesedu_ha5=?, asesedu_ha6=?, asesedu_ha7=?,
				asesedu_ha8=?, asesedu_ha9=?, asesedu_ha9_detail=?, asesedu_in1=?, asesedu_in2=?, asesedu_in3=?, asesedu_in4=?,
				asesedu_in5=?, asesedu_hasil1=?, asesedu_hasil2=?, asesedu_rencana_edukasi=?, asesedu_tgl=?, asesedu_jam=?, asesedu_user=? 
				WHERE noreg=?;`

	result := sr.DB.WithContext(ctx).Raw(query, req.Edukasi.KebEdu1, req.Edukasi.KebEdu2, req.Edukasi.KebEdu3, req.Edukasi.KebEdu4, req.Edukasi.KebEdu5,
		req.Edukasi.KebEdu6, req.Edukasi.KebEdu7, req.Edukasi.KebEdu8, req.Edukasi.KebEdu9, req.Edukasi.KebEdu10, req.Edukasi.KebEdu11, req.Edukasi.KebEdu11Detail, req.Tujuan.Tujuan1, req.Tujuan.Tujuan2, req.KempBelajar.KempBelajar1, req.KempBelajar.KempBelajar2, req.KempBelajar.KempBelajar3,
		req.MotivasiBelajar.MotivasiBel1, req.MotivasiBelajar.MotivasiBel2, req.MotivasiBelajar.MotivasiBel3, req.NilaiPasien.NilaiPasien1, req.NilaiPasien.NilaiPasien2, req.NilaiPasien.NilaiPasien3, req.NilaiPasien.NilaiPasien4, req.NilaiPasien.NilaiPasien5, req.NilaiPasien.NilaiPasien6, req.NilaiPasien.NilaiPasien6Detail, req.Hambatan.Hambatan1, req.Hambatan.Hambatan2, req.Hambatan.Hambatan3, req.Hambatan.Hambatan4, req.Hambatan.Hambatan5,
		req.Hambatan.Hambatan6, req.Hambatan.Hambatan7, req.Hambatan.Hambatan8, req.Hambatan.Hambatan9, req.Hambatan.Hambatan9Detail,
		req.IntervensiRes.Intervensi1, req.IntervensiRes.Intervensi2, req.IntervensiRes.Intervensi3, req.IntervensiRes.Intervensi4, req.IntervensiRes.Intervensi5,
		req.Hasil.Hasil1, req.Hasil.Hasil2, req.RencanaEdukasi, req.AsseEduTgl, req.AsseEduJam, req.AsseEduUser, req.NoReg).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data gagal disimpan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (sr *soapRepository) DetailSkrining(ctx context.Context, noreg string) (res soap.DcpptSoapPasien, err error) {
	query := `SELECT * from vicore_rme.dcppt_soap_pasien where noreg=?`
	result := sr.DB.WithContext(ctx).Raw(query, noreg).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil

}

func (sr *soapRepository) SaveAnamnesa(ctx context.Context, req dto.RequestSaveAnamnesa) (err error) {
	data := soap.Anamnesa{}
	query := `UPDATE vicore_rme.dcppt_soap_pasien  SET asesmed_keluh_utama=?, asesmed_jenpel=?, asesmed_rwyt_skrg=?, asesmed_rwyt_dulu=?, asesmed_rwyt_obat=?, asesmed_rwyt_peny_klrg=?, asesmed_rwyt_alergi=?, asesmed_rwyt_alergi_detail=?, asesmed_khus_pem_gigi1=?, asesmed_khus_pem_gigi2=?, asesmed_khus_pem_gigi3=?, asesmed_khus_pem_gigi4=?, asesmed_khus_pem_gigi5=?, asesmed_khus_pem_gigi5_detail=? WHERE noreg=?;`

	result := sr.DB.WithContext(ctx).Raw(query, req.AsesmedKeluhUtama, req.AsesmedJenpel,
		req.AsesmenRwtSkrg, req.AsesmenRwtDulu, req.AsesmenRwtObat, req.AsesmenRwtPenyKlrg, req.AsesmenRwtPenyAlergi,
		req.AsesmenRwtPenyAlergiDetail, req.AsesmenKhusPemGigi1, req.AsesmenKhusPemGigi2, req.AsesmenKhusPemGigi3,
		req.AsesmenKhusPemGigi4, req.AsesmenKhusPemGigi5, req.AsesmenKhusPemGigi5Detail, req.NoReg).Scan(&data)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data gagal disimpan", err.Error())
		return errors.New(message)
	}

	return nil
}

func (sr *soapRepository) GetAnamnesa(ctx context.Context, noreg string) (res soap.Anamnesa, err error) {
	query := `SELECT
	asesmed_keluh_utama AS keluhan,
	asesmed_jenpel AS jenpel,
	asesmed_rwyt_skrg AS riwayat_sekarang,
	asesmed_rwyt_dulu AS riwayat_dulu,
	asesmed_rwyt_obat AS riwayat_obat,
	asesmed_rwyt_peny_klrg AS penyakit_keluarga,
	asesmed_rwyt_alergi AS alergi,
	asesmed_rwyt_alergi_detail AS alergi_detail,
	asesmed_khus_pem_gigi1 AS gigi1,
	asesmed_khus_pem_gigi2 AS gigi2,
	asesmed_khus_pem_gigi3 AS gigi3,
	asesmed_khus_pem_gigi4 AS gigi4,
	asesmed_khus_pem_gigi5 AS gigi5,
	asesmed_khus_pem_gigi5_detail AS gigi_detail  from vicore_rme.dcppt_soap_pasien where noreg=?`
	result := sr.DB.WithContext(ctx).Raw(query, noreg).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}
