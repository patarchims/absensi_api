package mapper

import (
	"absensi_api/modules/farmasi"
	"absensi_api/modules/farmasi/dto"
)

type FarmasiMapperImpl struct {
}

func NewAntrianMapperImpl() IFarmasiMapper {
	return &FarmasiMapperImpl{}
}

func (m *FarmasiMapperImpl) ToFarmasiAntreanResep(data farmasi.AntreanResep) (ambilAntreanResponse dto.AmbilAntreanFarmasiResponse) {
	return dto.AmbilAntreanFarmasiResponse{
		NomorAntrean: data.NoAntrean,
		JenisResep:   "Non Racikan",
		Keterangan:   "-",
	}
}

func (m *FarmasiMapperImpl) ToStatusAntranFarmasiResponse(data farmasi.AntreanResep, statusAntrea farmasi.StatusAntrean) (statusAntrean dto.StatusAntreanFarmasiResponse) {
	return dto.StatusAntreanFarmasiResponse{
		NomorAntrean:   data.NoAntrean,
		KodeBooking:    data.KodeBooking,
		JenisResep:     "Non Racikan",
		AntreanPanggil: statusAntrea.Antreanpanggil,
		SisaAntrean:    statusAntrea.Sisaantrean,
		TotalAntrean:   statusAntrea.Totalantrean,
		Keterangan:     "-",
	}
}
