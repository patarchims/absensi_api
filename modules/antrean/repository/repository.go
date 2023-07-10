package repository

import (
	"absensi_api/modules/antrean"
	"absensi_api/modules/antrean/dto"
	"absensi_api/modules/antrean/entity"
	"absensi_api/modules/user"
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type antrianRepository struct {
	DB *gorm.DB
}

func NewAntrianRepository(db *gorm.DB) entity.AntrianRepository {
	return &antrianRepository{
		DB: db,
	}
}

func (ar *antrianRepository) DetailPoli(ctx context.Context, params map[string]interface{}) (res map[string]interface{}, err error) {
	var result map[string]interface{}

	kp := antrean.KPelayanan{}

	query := "SELECT namapoli,kodepoli " +
		"FROM vicore_lib.kpelayanan " +
		"WHERE  maping_bpjs = ? " +
		"LIMIT 1"
	rs := ar.DB.WithContext(ctx).Raw(query, params["kodepoli"]).Scan(&kp)

	if rs.Error != nil {
		log.Println(ctx, "[Error Query]", rs.Error)
	}
	if rs.RowsAffected > 0 {
		m := map[string]interface{}{
			"namapoli": kp.Pelayanan,
			"kodepoli": kp.KdBag,
		}
		result = m
	}

	return result, err
}

func (ar *antrianRepository) LastCalledNonBPJS(ctx context.Context, payload *dto.StatusAntreanRequestNonBPJS) (res antrean.LastCalled, err error) {
	query := "SELECT nomorantrean, angkaantrean FROM vicore_jkn.antrean_ol_pool " +
		"WHERE tanggalperiksa = ? AND kodedokter = ? ORDER BY angkaantrean DESC " +
		"LIMIT 1"
	rs := ar.DB.WithContext(ctx).Raw(query, payload.TanggalPeriksa, payload.KodeDokter).Scan(&res)
	if rs.Error != nil {
		log.Println(ctx, "[Error Query]", err)

	}

	return res, err
}

func (ar *antrianRepository) LastCalled(ctx context.Context, payload *dto.StatusAntrianRequest) (res antrean.LastCalled, err error) {

	query := "SELECT nomorantrean, angkaantrean FROM vicore_jkn.antrean_ol_pool " +
		"WHERE tanggalperiksa = ? AND kodedokter = ? ORDER BY angkaantrean DESC " +
		"LIMIT 1"
	rs := ar.DB.WithContext(ctx).Raw(query, payload.TanggalPeriksa, payload.KodeDokter).Scan(&res)
	if rs.Error != nil {
		log.Println(ctx, "[Error Query]", err)

	}

	return res, err
}

func (ar *antrianRepository) DetailTaripDokterByKodeDokterStr(ctx context.Context, kdDokter string) (res antrean.KtaripDokter, err error) {
	query := "SELECT  * FROM vicore_lib.ktaripdokter a " +
		"INNER JOIN vicore_hrd.kemployee b ON b.idk=a.iddokter WHERE  iddokter =?"

	rs := ar.DB.WithContext(ctx).Raw(query, kdDokter).Scan(&res)
	if rs.Error != nil {
		return res, err
	}
	if rs.RowsAffected > 0 {
		return res, nil
	}

	return res, err
}
func (ar *antrianRepository) DetailTaripDokterByKodeDokter(ctx context.Context, kdDokter int) (res antrean.KtaripDokter, err error) {
	query := "SELECT  * FROM vicore_lib.ktaripdokter a " +
		"INNER JOIN vicore_hrd.kemployee b ON b.idk=a.iddokter WHERE  iddokter =?"

	rs := ar.DB.WithContext(ctx).Raw(query, kdDokter).Scan(&res)
	if rs.Error != nil {
		return res, err
	}
	if rs.RowsAffected > 0 {
		return res, nil
	}

	return res, err
}

func (ar *antrianRepository) JmlAntreanNonBPJS(ctx context.Context, payload *dto.StatusAntreanRequestNonBPJS, kodeDokter string) (res int, err error) {
	type jmlAntrean struct {
		Jumlah int `json:"jumlah"`
	}
	var ja jmlAntrean

	query := "SELECT COUNT(*) AS Jumlah " +
		"FROM antrian_ol WHERE  tgl_periksa = ? AND kd_dokter = ? AND status = 'tunggu'"

	rs := ar.DB.WithContext(ctx).Raw(query, payload.TanggalPeriksa, kodeDokter).Scan(&ja)
	if rs.Error != nil {
		log.Println(ctx, "[Error Query]", err)
	}

	return ja.Jumlah, err
}

func (ar *antrianRepository) JmlAntrean(ctx context.Context, payload *dto.StatusAntrianRequest, kodeDokter string) (res int, err error) {

	type jmlAntrean struct {
		Jumlah int `json:"jumlah"`
	}
	var ja jmlAntrean

	query := "SELECT COUNT(*) AS Jumlah " +
		"FROM antrian_ol WHERE  tgl_periksa = ? AND kd_dokter = ? AND status = 'tunggu'"

	rs := ar.DB.WithContext(ctx).Raw(query, payload.TanggalPeriksa, kodeDokter).Scan(&ja)
	if rs.Error != nil {
		log.Println(ctx, "[Error Query]", err)
	}

	return ja.Jumlah, err
}

func (ar *antrianRepository) GetMobileJknByKodebooking(ctx context.Context, kodebooking string) (
	res dto.GetMobileJknByKodebookingDTO, err error) {

	query := `
		SELECT 
			a.no_antrian,
			b.spesialisasi,
			a.tujuan,
			b.Nama,
			b.maping_antrol,
			a.tgl_periksa
		FROM vicore_tmp.antrian_ol a
		JOIN vicore_lib.ktaripdokter  b ON b.iddokter = a.kd_dokter
		WHERE no_book = ?
	`

	result := ar.DB.WithContext(ctx).Raw(query, kodebooking).Scan(&res)
	if result.Error != nil || res.NoAntrian == "" {
		log.Println(ctx, "[Error Query]", err)
		return res, errors.New("Antrean dengan kode booking tersebut tidak ditemukan")
	}

	return res, nil
}

func (ar *antrianRepository) CheckAntreanNonBPJS(ctx context.Context, req dto.GetSisaAntrianRequest) (res dto.CheckAntreanNonBPJSResponse, err error) {

	query := `  SELECT   ket_update, status,  no_antrian , checked_in FROM vicore_tmp.antrian_ol WHERE no_book = ? `
	rs := ar.DB.WithContext(ctx).Raw(query, req.Kodebooking).Scan(&res)
	if rs.Error != nil {
		return res, err
	}
	if rs.RowsAffected > 0 {
		return res, err
	}
	return res, err

}

func (ar *antrianRepository) GetSisaAntreanNonBPJS(ctx context.Context, req dto.GetSisaAntrianRequest) (res dto.SisaAntreanNonBPJSResponse, err error) {

	kodeBook := dto.GetMobileJknByKodebookingDTO{}

	query := `  SELECT   *  FROM vicore_tmp.antrian_ol a
				JOIN vicore_lib.ktaripdokter b ON b.iddokter = a.kd_dokter
				WHERE no_book = ?
			`

	result := ar.DB.WithContext(ctx).Raw(query, req.Kodebooking).Scan(&kodeBook)

	if result.Error != nil || kodeBook.NoAntrian == "" {
		log.Println(ctx, "[Error Query]", err)
		return res, errors.New("Antrean dengan kode booking tersebut tidak ditemukan")
	}

	type SisaAntrean struct {
		Sisaantrean    int    `json:"sisa_antrean"`
		Antrianpanggil string `json:"antrian_panggil"`
		Waktutunggu    int    `json:"waktu_tunggu"`
	}

	var sisa SisaAntrean

	quers := `
	SELECT COUNT(*) AS sisaantrean, (COUNT(*)*? )*60 AS waktutunggu, no_antrian AS antrianpanggil FROM vicore_tmp.antrian_ol
	WHERE kd_dokter=SUBSTRING_INDEX((SUBSTRING_INDEX(?,'-',2) ),'-',-1) AND CAST(no_antrian AS SIGNED INTEGER)<CAST(RIGHT(?,3) AS SIGNED INTEGER) AND STATUS='tunggu'
	AND tgl_periksa=CONCAT(SUBSTRING(SUBSTRING_INDEX(?,'-',-1) ,1,4),'-',SUBSTRING(SUBSTRING_INDEX(?,'-',-1) ,5,2),'-', SUBSTRING(SUBSTRING_INDEX(?,'-',-1) ,7,2))
	`
	value := ar.DB.WithContext(ctx).Raw(quers, kodeBook.EstimasiPerPasien, req.Kodebooking, req.Kodebooking, req.Kodebooking, req.Kodebooking, req.Kodebooking).Scan(&sisa)

	if value.Error != nil {
		log.Println(ctx, "[Error Query]", err)
		return res, errors.New("Error query")
	}

	res.Nomorantrean = kodeBook.NoAntrian
	res.NamaPoli = kodeBook.Tujuan
	res.NamaDokter = kodeBook.Dokter
	res.SisaAntrean = sisa.Sisaantrean
	res.AntreanPanggil = sisa.Antrianpanggil
	res.WaktuTunggu = sisa.Waktutunggu
	res.Keterangan = "-"

	return res, nil
}

func (ar *antrianRepository) GetSisaAntrean(ctx context.Context, req dto.GetSisaAntrianRequest) (
	res dto.SisaAntreanResponse, err error) {

	kodeBook := dto.GetMobileJknByKodebookingDTO{}

	query := `  SELECT   *  FROM vicore_tmp.antrian_ol a
				JOIN vicore_lib.ktaripdokter b ON b.iddokter = a.kd_dokter
				WHERE no_book = ?
			`

	result := ar.DB.WithContext(ctx).Raw(query, req.Kodebooking).Scan(&kodeBook)

	if result.Error != nil || kodeBook.NoAntrian == "" {
		log.Println(ctx, "[Error Query]", err)
		return res, errors.New("Antrean dengan kode booking tersebut tidak ditemukan")
	}

	type SisaAntrean struct {
		Sisaantrean    int    `json:"sisa_antrean"`
		Antrianpanggil string `json:"antrian_panggil"`
		Waktutunggu    int    `json:"waktu_tunggu"`
	}

	var sisa SisaAntrean

	quers := `
	SELECT COUNT(*) AS sisaantrean ,(COUNT(*)*? )*60 AS waktutunggu,no_antrian AS antrianpanggil FROM vicore_tmp.antrian_ol
	WHERE kd_dokter=SUBSTRING_INDEX((SUBSTRING_INDEX(?,'-',2) ),'-',-1) AND CAST(no_antrian AS SIGNED INTEGER)<CAST(RIGHT(?,3) AS SIGNED INTEGER) AND STATUS='tunggu'
	AND tgl_periksa=CONCAT(SUBSTRING(SUBSTRING_INDEX(?,'-',-1) ,1,4),'-',SUBSTRING(SUBSTRING_INDEX(?,'-',-1) ,5,2),'-', SUBSTRING(SUBSTRING_INDEX(?,'-',-1) ,7,2))
	`
	value := ar.DB.WithContext(ctx).Raw(quers, kodeBook.EstimasiPerPasien, req.Kodebooking, req.Kodebooking, req.Kodebooking, req.Kodebooking, req.Kodebooking).Scan(&sisa)

	if value.Error != nil {
		log.Println(ctx, "[Error Query]", err)
		return res, errors.New("Error query")
	}

	res.Nomorantrean = kodeBook.NoAntrian
	res.NamaPoli = kodeBook.Tujuan
	res.NamaDokter = kodeBook.Dokter
	res.SisaAntrean = sisa.Sisaantrean
	res.AntreanPanggil = sisa.Antrianpanggil
	res.WaktuTunggu = sisa.Waktutunggu
	res.Keterangan = ""

	return res, nil
}

func (ar *antrianRepository) GetAntreanByKodeBooking(ctx context.Context, kodeBooking string) (
	antrianOL antrean.AntrianOl, err error) {

	if err = ar.DB.Where("no_book = ?", kodeBooking).Take(&antrianOL).Error; err != nil {
		return antrianOL, errors.New("Antrean tidak ditemukan")
	}

	if antrianOL.Status == "batal" {
		return antrianOL, errors.New("Antrean tidak dapat ditemukan atau sudah Dibatalkan")
	}

	if antrianOL.Status == "proses" {
		return antrianOL, errors.New("Pasien sudah dilayani antrean tidak dapat dibatalkan")
	}

	return antrianOL, nil
}

func (ar *antrianRepository) BatalAntrean(ctx context.Context, kodeBooking, keterangan string) (isSuccessBatal bool) {

	if err := ar.DB.Model(antrean.AntrianOl{}).
		Where("no_book = ? ", kodeBooking).
		Updates(antrean.AntrianOl{
			Kunci:      "lock",
			Batal:      "true",
			Status:     "batal",
			Keterangan: keterangan,
		}).Error; err != nil {

		return false
	}

	return true
}

// CHECK IN
func (ar *antrianRepository) CheckIn(ctx context.Context, kodeBooking string, waktu int64) (isSuccess bool) {

	t := time.UnixMilli(waktu)
	now := t.Format("2006-01-02 15:04:05")

	result := ar.DB.Model(antrean.AntrianOl{}).
		Where("no_book = ? ", kodeBooking).
		Updates(antrean.AntrianOl{
			CheckedIn: now,
		})
	if result.Error != nil || result.RowsAffected == 0 {
		return false
	}

	return true
}

func (ar *antrianRepository) CheckPasienDuplikat(ctx context.Context, noka string) (isDuplicate bool) {

	antrianOl := antrean.AntrianOl{}
	if err := ar.DB.Where("noka = ? ", noka).Take(&antrianOl).Error; err != nil {
		return false
	}

	return true
}

func (ar *antrianRepository) InsertPasienBaru(ctx context.Context, pasienBaru antrean.AntrianOl) (isSuccess bool, norm string) {
	result := ar.DB.Create(&pasienBaru)
	if result.Error != nil || result.RowsAffected == 0 {
		return false, ""
	}

	return true, "000000"
}

func (ar *antrianRepository) GetJadwalOperasi(ctx context.Context, tanggalAwal, tanggalAkhir string) (
	jadopOls []antrean.JadopOl, err error) {

	if err = ar.DB.Where("tgl_operasi BETWEEN ? AND ? ", tanggalAwal, tanggalAkhir).
		Find(&jadopOls).Error; err != nil {

		return jadopOls, err
	}

	return jadopOls, nil
}

func (ar *antrianRepository) GetKodeBookingOperasiByNoPeserta(ctx context.Context, noPeserta string) (
	jadopOls []antrean.JadopOl, err error) {

	if err = ar.DB.Where("noka = ? ", noPeserta).
		Find(&jadopOls).Error; err != nil {

		return jadopOls, err
	}

	return jadopOls, nil
}

// CEK ANTREAN BY NIK
func (ar *antrianRepository) CheckAntreanByNIK(ctx context.Context, req dto.GetAntrianNonBPJSRequest) (
	jumlah int64, err error) {

	// OLD
	// result := ar.DB.Table("vicore_tmp.antrian_ol ").
	// 	Select("*").
	// 	Where("nik = ?  AND kd_dokter = ? AND  status =?", req.Nik, req.Kodedokter, "tunggu").
	// 	Count(&jumlah)
	result := ar.DB.Table("vicore_tmp.antrian_ol ").
		Select("*").
		Where("nik = ?  AND  status =?", req.Nik, "tunggu").
		Count(&jumlah)

	if result.Error != nil {
		return jumlah, errors.New("Data tidak di temukan")
	}

	if jumlah > 0 {
		return jumlah, errors.New("Nomor antrean hanya dapat diambil 1 kali pada tanggal yang sama")
	}

	return jumlah, nil

}

// TODO nomorKartu, tglPeriksa, kodePoli string
func (ar *antrianRepository) CheckAntrean(ctx context.Context, req dto.GetAntrianRequest) (
	jumlah int64, err error) {

	// result := ar.DB.Table("vicore_tmp.antrian_ol ").
	// 	Select("*").
	// 	Where("noka = ?  AND kd_dokter = ? AND  status =?", req.Nomorkartu, req.Kodedokter, "tunggu").
	// 	Count(&jumlah)
	result := ar.DB.Table("vicore_tmp.antrian_ol ").
		Select("*").
		Where("nik = ?  AND  status =?", req.Nik, "tunggu").
		Count(&jumlah)
	if result.Error != nil {
		return jumlah, errors.New("Data tidak di temukan")
	}

	if jumlah > 0 {
		return jumlah, errors.New("Nomor antrean hanya dapat diambil 1 kali pada tanggal yang sama")
	}

	return jumlah, nil

}

func (ar *antrianRepository) CheckDokterLibur(ctx context.Context, tglPeriksa string, kodeDokter string) (
	dokterLiburs antrean.LiburOl, err error) {

	if err = ar.DB.Where("keterangan = ? AND tanggal = ?", kodeDokter, tglPeriksa).Find(&dokterLiburs).Error; err != nil {
		return dokterLiburs, err
	}

	return dokterLiburs, nil
}

func (ar *antrianRepository) CheckJadwalPraktek(ctx context.Context, tglPeriksa string, idDokter string) (
	jadwal int64, err error) {

	date, _ := time.Parse("2006-01-02", tglPeriksa)
	// Ubah Format hari menjadi loweercase
	hari := strings.ToLower(date.Format("Mon"))

	fmt.Println("Hari")
	fmt.Println(hari)

	query := `
		SELECT count(*)
		FROM his.ktaripdokter
		WHERE ` + hari + ` = 1 AND iddokter = ?
	`
	// JUMLAH
	result := ar.DB.WithContext(ctx).Raw(query, idDokter).Scan(&jadwal)
	if result.Error != nil {
		log.Println(ctx, "[Error Query]", err)
		return jadwal, err
	}

	return jadwal, nil
}

func (ar *antrianRepository) CheckKuota(ctx context.Context, tglPeriksa string, idDokter string, kuotaToday int) (isAvailable bool) {

	var jmlhDaftar int64
	var antrianOl antrean.AntrianOl

	resJmlhDaftar := ar.DB.Where("kd_dokter = ? AND tgl_periksa = ?", idDokter, tglPeriksa).
		Find(&antrianOl).
		Count(&jmlhDaftar)

	if resJmlhDaftar.Error != nil {
		return false
	}

	if int64(kuotaToday) <= jmlhDaftar {
		return false
	}

	return true
}

func (ar *antrianRepository) DetailProfilPasien(ctx context.Context, nik string) (dprofilpasien antrean.Dprofilpasien, err error) {

	query1 := `SELECT *  FROM vicore_his.dprofilpasien WHERE nik= ?  LIMIT 1`

	err = ar.DB.WithContext(ctx).
		Raw(query1, nik).
		Scan(&dprofilpasien).Error

	if err != nil {
		return dprofilpasien, err
	}

	return dprofilpasien, nil
}

func (ar *antrianRepository) GetDebiturByKd(ctx context.Context, strKode string) (res user.DebiturModel, err error) {
	query := "SELECT * FROM vicore_lib.kdebitur WHERE kode=? LIMIT 1"
	result := ar.DB.WithContext(ctx).Raw(query, strKode).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Data %s, tidak ditemukan", "Debitur")
		return res, errors.New(message)
	}

	return res, nil

}

func (ar *antrianRepository) InsertAntreanNONJKN(ctx context.Context, req dto.GetAntrianNonBPJSRequest, detailKTaripDokter antrean.KtaripDokter, kotaHariIni int, detailPoli antrean.KPelayanan, noRM string, debitur user.DebiturModel, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienNONBPJSDTO, err error) {
	// TODO : RS
	// CHANGE RSHP :> RS HARAPAN
	// CHANGE RSVI :> RS VITA INSANI
	// change RSTP :> RS TIARA
	// change METH :> RS METHODIST
	// chane RSAB :> RS FATIMAH KETAPANG

	query1 := `
		SELECT COALESCE(LPAD(CONVERT(@last_no_antrian :=MAX(no_antrian),SIGNED INTEGER)+1,3,0),'001') AS no_antre,
			CONCAT('RSAB-', ? ,'-',REPLACE(?,'-',''),COALESCE(LPAD(CONVERT(@last_no_antrian :=MAX(no_antrian),SIGNED INTEGER)+1,3,0),'001')) AS kobook,
			? AS date
		FROM vicore_tmp.antrian_ol
		WHERE tgl_periksa = ?
		AND kd_dokter = ?

	`
	type Result1 struct {
		NoAntre string
		Kobook  string
		Date    string
	}
	result1 := Result1{}
	err = ar.DB.WithContext(ctx).
		Raw(query1, detailKTaripDokter.Iddokter, req.Tanggalperiksa, req.Tanggalperiksa, req.Tanggalperiksa, detailKTaripDokter.Iddokter).
		Scan(&result1).Error

	if err != nil {
		fmt.Println("ERROR QUERY RESULT")
		log.Fatal(err.Error())
		return
	}

	// GET DETAIL DPROFILE PASIEN
	// dProfilePasien :=

	// Jumlah Antrian
	antrians := []antrean.AntrianOl{}
	if err = ar.DB.Where("status = ? AND tgl_periksa = ? AND kd_dokter = ?", "tunggu", req.Tanggalperiksa, detailKTaripDokter.Iddokter).Find(&antrians).Error; err != nil {
		return response, err
	}
	fmt.Println("Jumlah Antrean")
	fmt.Println(len(antrians))
	jumlahAntrian := len(antrians) + 1

	// GET TIME ELAPSED HERE
	timeElapsed := ar.getTimeElapsed(ctx, req.Tanggalperiksa, req.Kodedokter, int64(detailKTaripDokter.EstimasiPerPasien), int64(jumlahAntrian), detailKTaripDokter)

	var kodeDeb string
	var namaDeb string

	if req.KodeDebitur == "UMUM" {
		kodeDeb = "UMUM"
		namaDeb = "PRIBADI"
	} else {
		kodeDeb = debitur.Kode
		namaDeb = debitur.Debitur
	}

	data2 := antrean.AntrianOl{
		Id:                 detaiProfilPasien.Id,
		Nama:               detaiProfilPasien.Nama,
		Alamat:             detaiProfilPasien.Alamat,
		Dob:                detaiProfilPasien.Tgllahir,
		NoHp:               detaiProfilPasien.Hp,
		TimeElapsed:        timeElapsed,
		BookingOnsite:      "false",
		Notif:              "false",
		JenisAntreanPasien: "0",
		Batal:              "false",
		RegType:            "online",
		Kunci:              "unlock",
		Status:             "tunggu",
		Proses:             "false",
		Nik:                req.Nik,
		Jeniskunjungan:     strconv.Itoa(req.Jeniskunjungan),
		KodeTujuan:         detailPoli.Bagian,
		Tujuan:             detailPoli.Pelayanan,
		TglPeriksa:         req.Tanggalperiksa,
		KdDokter:           detailKTaripDokter.Iddokter,
		Dokter:             detailKTaripDokter.Nama,
		NoAntrian:          result1.NoAntre,
		KodeDebitur:        kodeDeb,
		Debitur:            namaDeb,
		BookDate:           time.Now().Format("2006-01-02 15:04:05"),
		NoBook:             result1.Kobook,
		JknNomorkk:         "0000000000000000",
		JknTanggallahir:    "000-00-00",
		JknKodeprop:        "00",
		JknKodedati2:       "0000",
		JknNamadati2:       "kosong",
		JknKodekec:         "0000",
		JknNamakec:         "kosong",
		JknKodekel:         "0000",
		JknNamakel:         "kosong",
		JknRw:              "00",
		JknRt:              "00",
		CheckedIn:          "",
	}

	ar.DB.Create(&data2)
	angkaAntrean, _ := strconv.Atoi(result1.NoAntre)

	response.Nomorantrean = result1.NoAntre
	response.Angkaantrean = angkaAntrean
	fmt.Println("Etimasi Dilayani")
	fmt.Println(timeElapsed)

	date, _ := time.Parse("2006-01-02 15:04:05", timeElapsed)
	fmt.Println("Etimasi dilayani")
	fmt.Println(date)

	sisaKuota := kotaHariIni - jumlahAntrian
	tanggal := date.Unix() * 1000
	response.Estimasidilayani = int(tanggal)
	response.Kodebooking = result1.Kobook
	response.Namapoli = detailPoli.Bagian
	response.Namadokter = detailKTaripDokter.Nama
	response.Sisakuotajkn = sisaKuota
	response.Kuotajkn = kotaHariIni
	response.Sisakuotanonjkn = sisaKuota
	response.Kuotanonjkn = kotaHariIni
	response.Norm = noRM
	response.Keterangan = "Peserta harap 60 menit lebih awal guna pencatatan administrasi."
	response.KodeDebitur = debitur.Kode
	response.NamaDebitur = debitur.Debitur
	response.TanggalPeriksa = req.Tanggalperiksa

	return response, nil
}

func (ar *antrianRepository) InsertAntreanMjkn(ctx context.Context, req dto.GetAntrianRequest, detailKTaripDokter antrean.KtaripDokter, kotaHariIni int, detailPoli antrean.KPelayanan, noRM string, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienDTO, err error) {

	// TODO : RS
	// CHANGE RSHP :> RS HARAPAN
	// CHANGE RSVI :> RS VITA INSANI
	// change RSTP :> RS TIARA
	// change METH :> RS METHODIST
	// chane RSAB :> RS FATIMAH KETAPANG

	query1 := `
		SELECT COALESCE(LPAD(CONVERT(@last_no_antrian :=MAX(no_antrian),SIGNED INTEGER)+1,3,0),'001') AS no_antre,
			CONCAT('RSAB-', ? ,'-',REPLACE(?,'-',''),COALESCE(LPAD(CONVERT(@last_no_antrian :=MAX(no_antrian),SIGNED INTEGER)+1,3,0),'001')) AS kobook,
			? AS date
		FROM vicore_tmp.antrian_ol
		WHERE tgl_periksa = ?
		AND kd_dokter = ?

	`
	type Result1 struct {
		NoAntre string
		Kobook  string
		Date    string
	}
	result1 := Result1{}
	err = ar.DB.WithContext(ctx).
		Raw(query1, detailKTaripDokter.Iddokter, req.Tanggalperiksa, req.Tanggalperiksa, req.Tanggalperiksa, detailKTaripDokter.Iddokter).
		Scan(&result1).Error

	if err != nil {
		fmt.Println("ERROR QUERY RESULT")
		log.Fatal(err.Error())
		return
	}

	// Jumlah Antrian
	antrians := []antrean.AntrianOl{}
	if err = ar.DB.Where("status = ? AND tgl_periksa = ? AND kd_dokter = ?", "tunggu", req.Tanggalperiksa, detailKTaripDokter.Iddokter).Find(&antrians).Error; err != nil {
		return response, err
	}
	fmt.Println("Jumlah Antrean")
	fmt.Println(len(antrians))
	jumlahAntrian := len(antrians) + 1

	// GET TIME ELAPSED HERE
	timeElapsed := ar.getTimeElapsed(ctx, req.Tanggalperiksa, strconv.Itoa(req.Kodedokter), int64(detailKTaripDokter.EstimasiPerPasien), int64(jumlahAntrian), detailKTaripDokter)

	data2 := antrean.AntrianOl{
		// PROFILE PASIEN
		Id:                 detaiProfilPasien.Id,
		Nama:               detaiProfilPasien.Nama,
		Dob:                detaiProfilPasien.Tgllahir,
		Alamat:             detaiProfilPasien.Alamat,
		TimeElapsed:        timeElapsed,
		BookingOnsite:      "false",
		Notif:              "false",
		JenisAntreanPasien: "0",
		Batal:              "false",
		RegType:            "online",
		Kunci:              "unlock",
		Status:             "tunggu",
		Proses:             "false",
		Nik:                req.Nik,
		Noka:               req.Nomorkartu,
		Jeniskunjungan:     strconv.Itoa(req.Jeniskunjungan),
		NoRujukan:          req.Nomorreferensi,
		NoHp:               req.Nohp,
		KodeTujuan:         detailPoli.Bagian,
		Tujuan:             detailPoli.Pelayanan,
		TglPeriksa:         req.Tanggalperiksa,
		KdDokter:           detailKTaripDokter.Iddokter,
		Dokter:             detailKTaripDokter.Nama,
		NoAntrian:          result1.NoAntre,
		KodeDebitur:        "BPJS",
		Debitur:            "JKN-BPJS",
		BookDate:           time.Now().Format("2006-01-02 15:04:05"),
		NoBook:             result1.Kobook,
		JknNomorkk:         "0000000000000000",
		JknTanggallahir:    "000-00-00",
		JknKodeprop:        "00",
		JknKodedati2:       "0000",
		JknNamadati2:       "kosong",
		JknKodekec:         "0000",
		JknNamakec:         "kosong",
		JknKodekel:         "0000",
		JknNamakel:         "kosong",
		JknRw:              "00",
		JknRt:              "00",
		CheckedIn:          "",
	}

	ar.DB.Create(&data2)
	angkaAntrean, _ := strconv.Atoi(result1.NoAntre)

	response.Nomorantrean = result1.NoAntre
	response.Angkaantrean = angkaAntrean
	fmt.Println("Etimasi Dilayani")
	fmt.Println(timeElapsed)

	date, _ := time.Parse("2006-01-02 15:04:05", timeElapsed)
	fmt.Println("Etimasi dilayani")
	fmt.Println(date)

	sisaKuota := kotaHariIni - jumlahAntrian
	tanggal := date.Unix() * 1000
	response.Estimasidilayani = int(tanggal)
	response.Kodebooking = result1.Kobook
	response.Namapoli = detailPoli.Bagian
	response.Namadokter = detailKTaripDokter.Nama
	response.Sisakuotajkn = sisaKuota
	response.Kuotajkn = kotaHariIni
	response.Sisakuotanonjkn = sisaKuota
	response.Kuotanonjkn = kotaHariIni
	response.Norm = noRM
	response.Keterangan = "Peserta harap 60 menit lebih awal guna pencatatan administrasi."

	return response, nil
}

// TIMEELAPSED
func (ar *antrianRepository) getTimeElapsed(ctx context.Context, tglPeriksa, kodeDokterRs string, estimasiPerPasien, jumlahAntrean int64, detailKTaripDokter antrean.KtaripDokter) string {
	date, _ := time.Parse("2006-01-02", tglPeriksa)
	number := strings.ToLower(date.Format("Mon"))

	var hari string
	switch number {
	case "mon":
		hari = detailKTaripDokter.Senin
	case "tue":
		hari = detailKTaripDokter.Selasa
	case "wed":
		hari = detailKTaripDokter.Rabu
	case "thu":
		hari = detailKTaripDokter.Kamis
	case "fri":
		hari = detailKTaripDokter.Jumat
	case "sat":
		hari = detailKTaripDokter.Sabtu
	}

	jam := strings.Split(hari, "|")
	jambuka := jam[0]

	minutesToAdd := jumlahAntrean * estimasiPerPasien

	timestampPelayanan := fmt.Sprintf("%s %s", tglPeriksa, jambuka)
	/**
	 * jika daftar setelah jam buka maka $estimasi = $minutes_to_add + $jam_daftar
	 * jika sebelumnya maka $estimasi = $minutes_to_add + $jam_buka
	 */

	jamPraktek, _ := time.Parse("2006-01-02 15:04:05", timestampPelayanan)

	if minutesToAdd == 0 {
		return timestampPelayanan
	} else {
		var timein time.Time
		timein = jamPraktek.Add(time.Minute * time.Duration(minutesToAdd))
		waktu := timein.Format("2006-01-02 15:04:05")
		return waktu
	}

}

func (ar *antrianRepository) CariPoli(ctx context.Context, kdPoli string) (res antrean.KPelayanan, err error) {
	query := "SELECT * FROM vicore_lib.kpelayanan WHERE maping_bpjs = ? LIMIT 1"
	rs := ar.DB.WithContext(ctx).Raw(query, kdPoli).Scan(&res)
	if rs.Error != nil {
		return res, err
	}
	if rs.RowsAffected > 0 {
		return res, err
	}
	return res, err
}

// GET JADWAL DOKTER
func (ar *antrianRepository) GetJadwalDokter(ctx context.Context, strKodePoli string, strToday string, strDay string) (res []antrean.LibKtaripDokter, err error) {
	query := `
	SELECT a.` + strToday + ` as jadwal,  a.` + strDay + ` AS layanan, a.iddokter AS id_dokter, b.nama AS nama_dokter FROM vicore_lib.ktaripdokter AS a LEFT JOIN vicore_hrd.kemployee AS b ON a.iddokter=b.idk WHERE a.maping_poli=?
	`
	result := ar.DB.WithContext(ctx).Raw(query, strKodePoli).Scan(&res)

	if result.Error != nil {
		message := fmt.Sprintf("Jadwal %s tidak ditemukan", "Dokter")
		return res, errors.New(message)
	}

	return res, err
}
