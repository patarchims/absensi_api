package mapper

import (
	"absensi_api/modules/antrean"
	antrian "absensi_api/modules/antrean"
	"absensi_api/modules/antrean/dto"
)

type IAntrianMapper interface {
	ToAntrianOlModelMapper(data dto.RegisterPasienBaruRequest) (antrianOL antrian.AntrianOl)
	ToJadwalOperasiDTO(jadopOls []antrian.JadopOl, isForPasien bool) (jadopOlsDTO []dto.JadwalOperasiDTO)
	ToSisaAntranDTO(res map[string]any) (data dto.SisaANtreanDTO)
	ToJadwalResponse(jadwal []antrean.LibKtaripDokter, hari string) (data []dto.JadwalDokterResponse)
}
