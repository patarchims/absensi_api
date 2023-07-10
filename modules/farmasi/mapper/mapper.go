package mapper

import (
	"absensi_api/modules/farmasi"
	"absensi_api/modules/farmasi/dto"
)

type IFarmasiMapper interface {
	ToFarmasiAntreanResep(data farmasi.AntreanResep) (ambilAntreanResponse dto.AmbilAntreanFarmasiResponse)
	ToStatusAntranFarmasiResponse(data farmasi.AntreanResep, statusAntrea farmasi.StatusAntrean) (statusAntrean dto.StatusAntreanFarmasiResponse)
}
