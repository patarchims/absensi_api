package entity

import (
	"absensi_api/modules/pelayanan"
	"context"
)

type PelayanaRepository interface {
	GetAllPoli(ctx context.Context) (res []pelayanan.KPelayanan, err error)
	GetPelayananByAllow(ctx context.Context) (res []pelayanan.KPelayanan, err error)
	GetHasilRadiologiByID(ID string, ctx context.Context) (res []pelayanan.DPenmlablain, err error)
	GetPenLabByID(ID string, ctx context.Context) (res []pelayanan.DPenmlab, err error)
	GetRiwayatPelayananDRegister(ID string, ctx context.Context) (res []pelayanan.DRegister, err error)
	GetRiwayatBilling(ID string, ctx context.Context) (res []pelayanan.DRekap, err error)
	GetHistoryBilling(ctx context.Context, norm string) (res []pelayanan.DRekap, err error)
	GetHistory(ctx context.Context, norm string) (res pelayanan.DRekap, err error)
}
