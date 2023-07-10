package entity

import (
	"absensi_api/modules/antrean"
	antrian "absensi_api/modules/antrean"
	"absensi_api/modules/antrean/dto"
	"absensi_api/modules/user"
	"context"
)

// AntrianUseCase
type AntrianUseCase interface {
	GetStatusAntrean(ctx context.Context, payload *dto.StatusAntrianRequest, detailPoli antrian.KPelayanan) (res dto.StatusAntreanDTO, err error)
	GetStatusAntreanNonBPJS(ctx context.Context, payload *dto.StatusAntreanRequestNonBPJS, detailPoli antrian.KPelayanan) (res dto.StatusAntreanDTO, err error)

	GetMobileJknByKodebooking(ctx context.Context, req dto.GetSisaAntrianRequest) (res map[string]any, err error)
	BatalAntrean(ctx context.Context, req dto.BatalAntreanRequest) (isSuccessBatal bool, err error)
	RegisterPasienBaru(ctx context.Context, req dto.RegisterPasienBaruRequest) (res dto.ResPasienBaru, err error)
	AmbilAntrean(ctx context.Context, req dto.GetAntrianRequest, detailPoli antrian.KPelayanan, detaiProfilPasien antrian.Dprofilpasien) (response dto.InsertPasienDTO, err error)
	ValidasiTanggal(ctx context.Context, req dto.StatusAntrianRequest) (isTrue bool)
	ValidasiDate(ctx context.Context, req string) (isTrue bool)
	GetJadwalDokter(ctx context.Context, req dto.GetJadwalDokterRequest) (res []dto.JadwalDokterResponse, err error)

	// ANTREAN NON BPJS
	AmbilAntreanNONBPJS(ctx context.Context, req dto.GetAntrianNonBPJSRequest, detailPoli antrean.KPelayanan, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienNONBPJSDTO, err error)
}

// AntrianRepository
type AntrianRepository interface {
	LastCalledNonBPJS(ctx context.Context, payload *dto.StatusAntreanRequestNonBPJS) (res antrian.LastCalled, err error)
	LastCalled(ctx context.Context, payload *dto.StatusAntrianRequest) (res antrian.LastCalled, err error)
	JmlAntreanNonBPJS(ctx context.Context, payload *dto.StatusAntreanRequestNonBPJS, kodeDokter string) (res int, err error)
	JmlAntrean(ctx context.Context, payload *dto.StatusAntrianRequest, kodeDokter string) (res int, err error)
	DetailTaripDokterByKodeDokterStr(ctx context.Context, kdDokter string) (res antrian.KtaripDokter, err error)
	DetailTaripDokterByKodeDokter(ctx context.Context, kdDokter int) (res antrian.KtaripDokter, err error)
	CariPoli(ctx context.Context, kdPoli string) (res antrian.KPelayanan, err error)
	GetMobileJknByKodebooking(ctx context.Context, kodebooking string) (res dto.GetMobileJknByKodebookingDTO, err error)

	GetSisaAntrean(ctx context.Context, req dto.GetSisaAntrianRequest) (res dto.SisaAntreanResponse, err error)
	GetSisaAntreanNonBPJS(ctx context.Context, req dto.GetSisaAntrianRequest) (res dto.SisaAntreanNonBPJSResponse, err error)
	CheckAntreanNonBPJS(ctx context.Context, req dto.GetSisaAntrianRequest) (res dto.CheckAntreanNonBPJSResponse, err error)

	GetAntreanByKodeBooking(ctx context.Context, kodeBooking string) (antrianOL antrian.AntrianOl, err error)
	BatalAntrean(ctx context.Context, kodeBooking, keterangan string) (isSuccessBatal bool)
	CheckIn(ctx context.Context, kodeBooking string, waktu int64) (isSuccess bool)
	CheckPasienDuplikat(ctx context.Context, noka string) (isDuplicate bool)
	InsertPasienBaru(ctx context.Context, pasienBaru antrian.AntrianOl) (isSuccess bool, norm string)
	GetJadwalOperasi(ctx context.Context, tanggalAwal, tanggalAkhir string) (jadopOls []antrian.JadopOl, err error)
	GetKodeBookingOperasiByNoPeserta(ctx context.Context, noPeserta string) (jadopOls []antrian.JadopOl, err error)
	CheckAntrean(ctx context.Context, req dto.GetAntrianRequest) (jumlah int64, err error)
	CheckDokterLibur(ctx context.Context, tglPeriksa string, kodeDokter string) (dokterLiburs antrian.LiburOl, err error)
	CheckJadwalPraktek(ctx context.Context, tglPeriksa string, idDokter string) (jadwal int64, err error)
	CheckKuota(ctx context.Context, tglPeriksa string, idDokter string, kuotaToday int) (isAvailable bool)
	DetailProfilPasien(ctx context.Context, noRM string) (dprofilpasien antrian.Dprofilpasien, err error)
	InsertAntreanMjkn(ctx context.Context, req dto.GetAntrianRequest, detailKTaripDokter antrian.KtaripDokter, kotaHariIni int, detailPoli antrian.KPelayanan, noRM string, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienDTO, err error)

	// JADWAL DOKTER
	GetJadwalDokter(ctx context.Context, strKodePoli string, strToday string, strDay string) (res []antrean.LibKtaripDokter, err error)

	// ANTREAN NON BPJS
	InsertAntreanNONJKN(ctx context.Context, req dto.GetAntrianNonBPJSRequest, detailKTaripDokter antrian.KtaripDokter, kotaHariIni int, detailPoli antrian.KPelayanan, noRM string, debitur user.DebiturModel, detaiProfilPasien antrean.Dprofilpasien) (response dto.InsertPasienNONBPJSDTO, err error)
	CheckAntreanByNIK(ctx context.Context, req dto.GetAntrianNonBPJSRequest) (jumlah int64, err error)
	GetDebiturByKd(ctx context.Context, strKode string) (res user.DebiturModel, err error)
}
