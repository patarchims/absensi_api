package entity

import (
	"absensi_api/modules/pelayanan"
)

type PelayanaRepository interface {
	GetAllPoliRepository() (res []pelayanan.KPelayanan, err error)
	GetPelayananByAllowRepository() (res []pelayanan.KPelayanan, err error)
	GetHasilRadiologiByIDRepository(ID string) (res []pelayanan.DPenmlablain, err error)
	GetPenLabByIDRepository(ID string) (res []pelayanan.DPenmlab, err error)
	GetRiwayatPelayananDRegisterRepository(ID string) (res []pelayanan.DRegister, err error)
	GetRiwayatBillingRepository(ID string) (res []pelayanan.DRekap, err error)
	GetHistoryBillingRepository(norm string) (res []pelayanan.DRekap, err error)
	GetHistoryRepository(norm string) (res pelayanan.DRekap, err error)
}
