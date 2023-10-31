package entity

import (
	"absensi_api/modules/antrean"
	"absensi_api/modules/antrean/dto"
	"absensi_api/modules/user"
)

// AntrianUseCase
type AntrianUseCase interface {
	BatalAntreanUsecase(req dto.BatalAntreanRequest) (isSuccessBatal bool, err error)
	ValidasiDateUsecase(req string) (isTrue bool)
	GetStatusAntreanNonBPJSUsecase(payload *dto.StatusAntreanRequestNonBPJS, detailPoli antrean.KPelayanan) (res dto.StatusAntreanDTO, err error)
	GetStatusAntreanUsecase(payload *dto.StatusAntrianRequest, detailPoli antrean.KPelayanan) (res dto.StatusAntreanDTO, err error)
	RegisterPasienBaruUsecase(req dto.RegisterPasienBaruRequest) (res dto.ResPasienBaru, err error)
	GetMobileJknByKodebookingUsecase(req dto.GetSisaAntrianRequest) (res map[string]any, err error)
	AmbilAntreanUsecase(req dto.GetAntrianRequest, detailPoli antrean.KPelayanan, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienDTO, err error)
	ValidasiTanggalUsecase(req dto.StatusAntrianRequest) (isTrue bool)
	GetJadwalDokterUsecase(req dto.GetJadwalDokterRequest) (res []dto.JadwalDokterResponse, err error)
	AmbilAntreanNONBPJSUsecase(req dto.GetAntrianNonBPJSRequest, detailPoli antrean.KPelayanan, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienNONBPJSDTO, err error)
}

// AntrianRepository
type AntrianRepository interface {
	CariPoliRepository(kdPoli string) (res antrean.KPelayanan, err error)
	GetJadwalOperasiRepository(tanggalAwal, tanggalAkhir string) (jadopOls []antrean.JadopOl, err error)
	GetKodeBookingOperasiByNoPesertaRepository(noPeserta string) (jadopOls []antrean.JadopOl, err error)
	CheckAntreanNonBPJSRepository(req dto.GetSisaAntrianRequest) (res dto.CheckAntreanNonBPJSResponse, err error)
	DetailProfilPasienRepository(noRM string) (dprofilpasien antrean.Dprofilpasien, err error)
	CheckAntreanRepository(req dto.GetAntrianRequest) (jumlah int64, err error)
	DetailTaripDokterByKodeDokterRepository(kdDokter int) (res antrean.KtaripDokter, err error)
	CheckKuotaRepository(tglPeriksa string, idDokter string, kuotaToday int) (isAvailable bool)
	CheckInRepository(kodeBooking string, waktu int64) (isSuccess bool)
	DetailTaripDokterByKodeDokterStrRepository(kdDokter string) (res antrean.KtaripDokter, err error)
	LastCalledNonBPJSRepository(payload *dto.StatusAntreanRequestNonBPJS) (res antrean.LastCalled, err error)
	JmlAntreanNonBPJSRepository(payload *dto.StatusAntreanRequestNonBPJS, kodeDokter string) (res int, err error)
	GetSisaAntreanNonBPJSRepository(req dto.GetSisaAntrianRequest) (res dto.SisaAntreanNonBPJSResponse, err error)
	GetSisaAntreanRepository(req dto.GetSisaAntrianRequest) (res dto.SisaAntreanResponse, err error)
	LastCalledRepository(payload *dto.StatusAntrianRequest) (res antrean.LastCalled, err error)
	JmlAntreanRepository(payload *dto.StatusAntrianRequest, kodeDokter string) (res int, err error)

	GetMobileJknByKodebookingRepository(kodebooking string) (res dto.GetMobileJknByKodebookingDTO, err error)

	GetAntreanByKodeBookingRepository(kodeBooking string) (antrianOL antrean.AntrianOl, err error)
	BatalAntreanRepository(kodeBooking, keterangan string) (isSuccessBatal bool)
	CheckPasienDuplikatRepository(noka string) (isDuplicate bool)
	InsertPasienBaruRepository(pasienBaru antrean.AntrianOl) (isSuccess bool, norm string)
	CheckAntreanByNIKRepository(req dto.GetAntrianNonBPJSRequest) (jumlah int64, err error)
	CheckDokterLiburRepository(tglPeriksa string, kodeDokter string) (dokterLiburs antrean.LiburOl, err error)
	InsertAntreanMjknRepository(req dto.GetAntrianRequest, detailKTaripDokter antrean.KtaripDokter, kotaHariIni int, detailPoli antrean.KPelayanan, noRM string, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienDTO, err error)
	// CheckJadwalPraktekRepository(tglPeriksa string, idDokter string) (jadwal int64, err error)

	// JADWAL DOKTER
	GetJadwalDokterRepository(strKodePoli string, strToday string, strDay string) (res []antrean.LibKtaripDokter, err error)

	// ANTREAN NON BPJS
	GetDebiturByKdRepository(strKode string) (res user.DebiturModel, err error)
	InsertAntreanNONJKNRepository(req dto.GetAntrianNonBPJSRequest, detailKTaripDokter antrean.KtaripDokter, kotaHariIni int, detailPoli antrean.KPelayanan, noRM string, debitur user.DebiturModel, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienNONBPJSDTO, err error)
}
