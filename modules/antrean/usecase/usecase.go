package usecase

import (
	"absensi_api/modules/antrean"
	"absensi_api/modules/antrean/dto"
	"absensi_api/modules/antrean/entity"
	"absensi_api/modules/antrean/mapper"
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type antrianUseCase struct {
	antrianRepository entity.AntrianRepository
	IAntrianMapper    mapper.IAntrianMapper
}

func NewAntrianUseCase(ar entity.AntrianRepository, IAntrianMapper mapper.IAntrianMapper) entity.AntrianUseCase {
	return &antrianUseCase{
		antrianRepository: ar,
		IAntrianMapper:    IAntrianMapper,
	}
}

func (au *antrianUseCase) GetStatusAntreanNonBPJS(ctx context.Context, payload *dto.StatusAntreanRequestNonBPJS, detailPoli antrean.KPelayanan) (res dto.StatusAntreanDTO, err error) {
	detailKTaripDokter, err := au.antrianRepository.DetailTaripDokterByKodeDokterStrRepository(payload.KodeDokter)
	if err != nil || detailKTaripDokter.Iddokter == "" {
		message := fmt.Sprintf("Kode Dokter  %s   tidak ditemukan", payload.KodeDokter)
		return res, errors.New(message)
	}
	lastCalled, _ := au.antrianRepository.LastCalledNonBPJS(ctx, payload)
	jmlAntrean, _ := au.antrianRepository.JmlAntreanNonBPJS(ctx, payload, detailKTaripDokter.Iddokter)

	antreanPanggil := "-"
	if lastCalled.Nomorantrean != "" {
		antreanPanggil = lastCalled.Nomorantrean
	}

	tanggal2, _ := time.Parse("2006-01-02", payload.TanggalPeriksa)
	hari := strings.ToLower(tanggal2.Format("Mon"))

	var kuotaHari int

	switch hari {
	case "mon":
		kuotaHari = detailKTaripDokter.QuotaPasienMon
	case "tue":
		kuotaHari = detailKTaripDokter.QuotaPasienTue
	case "wed":
		kuotaHari = detailKTaripDokter.QuotaPasienWed
	case "thu":
		kuotaHari = detailKTaripDokter.QuotaPasienThu
	case "fri":
		kuotaHari = detailKTaripDokter.QuotaPasienFri
	case "sat":
		kuotaHari = detailKTaripDokter.QuotaPasienSat

	}

	sisaKuota := kuotaHari - jmlAntrean
	res.Namapoli = detailPoli.Bagian
	res.Namadokter = detailKTaripDokter.Nama
	res.Totalantrean = jmlAntrean
	res.Sisaantrean = jmlAntrean
	res.Antreanpanggil = antreanPanggil
	res.Sisakuotajkn = sisaKuota
	res.Kuotajkn = kuotaHari
	res.Sisakuotanonjkn = sisaKuota
	res.Kuotanonjkn = kuotaHari
	res.Keterangan = ""

	return res, nil
}

func (au *antrianUseCase) GetStatusAntrean(ctx context.Context, payload *dto.StatusAntrianRequest, detailPoli antrean.KPelayanan) (res dto.StatusAntreanDTO, err error) {

	detailKTaripDokter, err := au.antrianRepository.DetailTaripDokterByKodeDokter(ctx, payload.KodeDokter)
	if err != nil || detailKTaripDokter.Iddokter == "" {
		str := strconv.Itoa(payload.KodeDokter)
		message := fmt.Sprintf("Kode Dokter  %s   tidak ditemukan", str)
		return res, errors.New(message)
	}
	lastCalled, _ := au.antrianRepository.LastCalled(ctx, payload)

	jmlAntrean, _ := au.antrianRepository.JmlAntrean(ctx, payload, detailKTaripDokter.Iddokter)

	antreanPanggil := "-"
	if lastCalled.Nomorantrean != "" {
		antreanPanggil = lastCalled.Nomorantrean
	}

	tanggal2, _ := time.Parse("2006-01-02", payload.TanggalPeriksa)
	hari := strings.ToLower(tanggal2.Format("Mon"))

	var kuotaHari int

	switch hari {
	case "mon":
		kuotaHari = detailKTaripDokter.QuotaPasienMon
	case "tue":
		kuotaHari = detailKTaripDokter.QuotaPasienTue
	case "wed":
		kuotaHari = detailKTaripDokter.QuotaPasienWed
	case "thu":
		kuotaHari = detailKTaripDokter.QuotaPasienThu
	case "fri":
		kuotaHari = detailKTaripDokter.QuotaPasienFri
	case "sat":
		kuotaHari = detailKTaripDokter.QuotaPasienSat

	}

	sisaKuota := kuotaHari - jmlAntrean
	res.Namapoli = detailPoli.Bagian
	res.Namadokter = detailKTaripDokter.Nama
	res.Totalantrean = jmlAntrean
	res.Sisaantrean = jmlAntrean
	res.Antreanpanggil = antreanPanggil
	res.Sisakuotajkn = sisaKuota
	res.Kuotajkn = kuotaHari
	res.Sisakuotanonjkn = sisaKuota
	res.Kuotanonjkn = kuotaHari
	res.Keterangan = ""

	return res, nil
}

func (au *antrianUseCase) GetMobileJknByKodebooking(ctx context.Context, req dto.GetSisaAntrianRequest) (res map[string]any, err error) {

	m := map[string]any{}

	result, err := au.antrianRepository.GetMobileJknByKodebooking(ctx, req.Kodebooking)
	if err != nil || result.NoAntrian == "" {
		return res, err
	}

	return m, nil

}

func (au *antrianUseCase) BatalAntrean(ctx context.Context, req dto.BatalAntreanRequest) (isSuccessBatal bool, err error) {

	antrean, err := au.antrianRepository.GetAntreanByKodeBooking(ctx, req.Kodebooking)
	if err != nil {
		return false, err
	}

	isSuccess := au.antrianRepository.BatalAntrean(ctx, antrean.NoBook, req.Keterangan)
	if !isSuccess {
		message := fmt.Sprintf("Data %s gagal diupdate", req.Kodebooking)
		return false, errors.New(message)
	}

	return true, nil
}

func (au *antrianUseCase) RegisterPasienBaru(ctx context.Context, req dto.RegisterPasienBaruRequest) (res dto.ResPasienBaru, err error) {

	exists := au.antrianRepository.CheckPasienDuplikatRepository(req.Nomorkartu)

	if exists {
		message := fmt.Sprintf("Data dengan nomor kartu %s sudah pernah dientrikan", req.Nomorkartu)
		return res, errors.New(message)
	}

	mapperPayload := au.IAntrianMapper.ToAntrianOlModelMapper(req)

	isSuccess, norm := au.antrianRepository.InsertPasienBaru(ctx, mapperPayload)
	if !isSuccess {
		message := fmt.Sprintf("Data %s gagal simpan ", req.Nik)
		return res, errors.New(message)
	}

	res.Norm = norm

	return res, nil
}

func (au *antrianUseCase) AmbilAntreanNONBPJS(ctx context.Context, req dto.GetAntrianNonBPJSRequest, detailPoli antrean.KPelayanan, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienNONBPJSDTO, err error) {
	// validasi nomor antrean hanya boleh diambil satu kali pada tanggal dan poli yang sama
	alreadyGetAntrean, err := au.antrianRepository.CheckAntreanByNIK(ctx, req)
	if err != nil || alreadyGetAntrean > 0 {
		return response, err
	}

	// DETAIL KTARIPDOKTER
	detailKTaripDokter, err := au.antrianRepository.DetailTaripDokterByKodeDokterStrRepository(req.Kodedokter)
	if err != nil || detailKTaripDokter.Iddokter == "" {
		message := fmt.Sprintf("Kode dokter %s tidak ditemukan", req.Kodedokter)
		return response, errors.New(message)
	}

	var jumlahJadwal = detailKTaripDokter.Mon + detailKTaripDokter.Tue + detailKTaripDokter.Wed + detailKTaripDokter.Thu + detailKTaripDokter.Fri + detailKTaripDokter.Sat

	date, _ := time.Parse("2006-01-02", req.Tanggalperiksa)
	hari := strings.ToLower(date.Format("Mon"))

	var kuota int
	var jadwalToday int

	switch hari {
	case "mon":
		kuota = detailKTaripDokter.QuotaPasienMon
		jadwalToday = detailKTaripDokter.Mon
	case "tue":
		kuota = detailKTaripDokter.QuotaPasienTue
		jadwalToday = detailKTaripDokter.Tue
	case "wed":
		kuota = detailKTaripDokter.QuotaPasienWed
		jadwalToday = detailKTaripDokter.Wed
	case "thu":
		kuota = detailKTaripDokter.QuotaPasienThu
		jadwalToday = detailKTaripDokter.Thu
	case "fri":
		kuota = detailKTaripDokter.QuotaPasienFri
		jadwalToday = detailKTaripDokter.Fri
	case "sat":
		kuota = detailKTaripDokter.QuotaPasienSat
		jadwalToday = detailKTaripDokter.Sat
	case "sun":
		kuota = 0
		jadwalToday = detailKTaripDokter.Sun
	}

	if jumlahJadwal == 0 {
		message := fmt.Sprintf("Jadwal dokter %s belum tersedia, silahkan rescheduile tanggal dan jam praktek lainnya", detailKTaripDokter.Nama)
		return response, errors.New(message)
	}

	if jadwalToday == 0 {
		message := fmt.Sprintf("Pendaftaran ke %s Sedang Tutup", detailPoli.Pelayanan)
		return response, errors.New(message)

	}

	// VALIDASI POLI TUTUP ATAU KUOTA HABIS
	checkKuota := au.antrianRepository.CheckKuota(ctx, req.Tanggalperiksa, detailKTaripDokter.Iddokter, kuota)

	if !checkKuota {
		message := fmt.Sprintf("%s sudah tutup, kuota habis", detailPoli.Pelayanan)
		return response, errors.New(message)
	}

	// AMBIL DETAIL DEBITUR
	// debitur, err := uh.UserRepository.GetDebitur(c)
	// au.UserRepository.GetDebitur(ctx)
	debitur, _ := au.antrianRepository.GetDebiturByKd(ctx, req.KodeDebitur)
	// au.antrianRepository.

	result, err := au.antrianRepository.InsertAntreanNONJKN(ctx, req, detailKTaripDokter, kuota, detailPoli, req.Norm, debitur, detaiProfilPasien)
	if err != nil || result.Kodebooking == "" {
		log.Fatal(err.Error())
		return response, err
	}

	return result, nil

}

func (au *antrianUseCase) AmbilAntrean(ctx context.Context, req dto.GetAntrianRequest, detailPoli antrean.KPelayanan, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienDTO, err error) {

	// validasi nomor antrean hanya boleh diambil satu kali pada tanggal dan poli yang sama
	alreadyGetAntrean, err := au.antrianRepository.CheckAntrean(ctx, req)
	if err != nil || alreadyGetAntrean > 0 {
		return response, err
	}

	// DETAIL KTARIPDOKTER
	detailKTaripDokter, err := au.antrianRepository.DetailTaripDokterByKodeDokter(ctx, req.Kodedokter)
	if err != nil || detailKTaripDokter.Iddokter == "" {
		str := strconv.Itoa(req.Kodedokter)
		message := fmt.Sprintf("Kode dokter %s tidak ditemukan", str)
		return response, errors.New(message)
	}

	var jumlahJadwal = detailKTaripDokter.Mon + detailKTaripDokter.Tue + detailKTaripDokter.Wed + detailKTaripDokter.Thu + detailKTaripDokter.Fri + detailKTaripDokter.Sat

	date, _ := time.Parse("2006-01-02", req.Tanggalperiksa)
	hari := strings.ToLower(date.Format("Mon"))

	var kuota int
	var jadwalToday int

	switch hari {
	case "mon":
		kuota = detailKTaripDokter.QuotaPasienMon
		jadwalToday = detailKTaripDokter.Mon
	case "tue":
		kuota = detailKTaripDokter.QuotaPasienTue
		jadwalToday = detailKTaripDokter.Tue
	case "wed":
		kuota = detailKTaripDokter.QuotaPasienWed
		jadwalToday = detailKTaripDokter.Wed
	case "thu":
		kuota = detailKTaripDokter.QuotaPasienThu
		jadwalToday = detailKTaripDokter.Thu
	case "fri":
		kuota = detailKTaripDokter.QuotaPasienFri
		jadwalToday = detailKTaripDokter.Fri
	case "sat":
		kuota = detailKTaripDokter.QuotaPasienSat
		jadwalToday = detailKTaripDokter.Sat
	case "sun":
		kuota = 0
		jadwalToday = detailKTaripDokter.Sun
	}

	if jumlahJadwal == 0 {
		message := fmt.Sprintf("Jadwal dokter %s belum tersedia, silahkan rescheduile tanggal dan jam praktek lainnya", detailKTaripDokter.Nama)
		return response, errors.New(message)
	}

	if jadwalToday == 0 {
		message := fmt.Sprintf("Pendaftaran ke %s Sedang Tutup", detailPoli.Pelayanan)
		return response, errors.New(message)

	}

	dokterCuti, _ := au.antrianRepository.CheckDokterLibur(ctx, req.Tanggalperiksa, detailKTaripDokter.Iddokter)
	if dokterCuti.Keterangan != "" {
		message := fmt.Sprintf("Hari Libur %s ,  dalam rangka %s", dokterCuti.Deskripsi, dokterCuti.CatatanLibur)
		return response, errors.New(message)
	}

	// VALIDASI POLI TUTUP ATAU KUOTA HABIS
	checkKuota := au.antrianRepository.CheckKuota(ctx, req.Tanggalperiksa, detailKTaripDokter.Iddokter, kuota)

	if !checkKuota {
		message := fmt.Sprintf("%s sudah tutup, kuota habis", detailPoli.Pelayanan)
		return response, errors.New(message)
	}

	result, err := au.antrianRepository.InsertAntreanMjkn(ctx, req, detailKTaripDokter, kuota, detailPoli, req.Norm, detaiProfilPasien)
	if err != nil || result.Kodebooking == "" {
		log.Fatal(err.Error())
		return response, err
	}

	return result, nil
}

// VALIDASI TANGGAL
func (au *antrianUseCase) ValidasiTanggal(ctx context.Context, req dto.StatusAntrianRequest) (isTrue bool) {
	value := "((19|20)\\d\\d)-(0?[1-9]|1[012])-(0?[1-9]|[12][0-9]|3[01])"
	re := regexp.MustCompile(value)

	return re.MatchString(req.TanggalPeriksa)
}

// DATA VALIDATION
func (au *antrianUseCase) ValidasiDate(ctx context.Context, req string) (isTrue bool) {
	value := "((19|20)\\d\\d)-(0?[1-9]|1[012])-(0?[1-9]|[12][0-9]|3[01])"
	re := regexp.MustCompile(value)
	return re.MatchString(req)
}

// GET INFORMASI JADWAL ANTREAN
func (au *antrianUseCase) GetJadwalDokter(ctx context.Context, req dto.GetJadwalDokterRequest) (res []dto.JadwalDokterResponse, err error) {
	// LAKUKAN QUERY JADWAL DOKTER PADA REPOSITORY LAYER
	date, _ := time.Parse("2006-01-02", req.TanggalPeriksa)
	hari := strings.ToLower(date.Format("Mon"))

	// var kuota int
	var jadwalToday string

	switch hari {
	case "mon":
		jadwalToday = "senin"
	case "tue":
		jadwalToday = "selasa"
	case "wed":
		jadwalToday = "rabu"
	case "thu":
		jadwalToday = "kamis"
	case "fri":
		jadwalToday = "jumat"
	case "sat":
		jadwalToday = "sabtu"
	case "sun":
		jadwalToday = "minggu"
	}

	jadwal, err := au.antrianRepository.GetJadwalDokter(ctx, req.KodePoli, jadwalToday, hari)
	if err != nil {
		return res, err
	}

	mapperPayload := au.IAntrianMapper.ToJadwalResponse(jadwal, hari)

	return mapperPayload, nil
}
