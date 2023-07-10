package entity

import (
	"absensi_api/modules/obrolan"
	"absensi_api/modules/obrolan/dto"
	"context"

	"github.com/morkid/paginate"
)

type OborolanUseCase interface{}

type OborolanRepository interface {
	SaveMessage(ctx context.Context, req dto.RequestObrolan) (er error)
	SaveObrolan(ctx context.Context, req dto.Request) (er error)
	GetDataObrolan(ctx context.Context, nik string) (obrolan []obrolan.PesanObrolan, err error)
	GetAllInbox(ctx context.Context, nik string) (value []obrolan.Inbox, err error)
	GetInboxWithPagination(ctx context.Context) (value paginate.Page)
	GetInboxWithReadBy(ctx context.Context, nik string) (value []obrolan.Inbox, err error)
	InsertInboxByNik(ctx context.Context, nik string, idInbox int) (err error)
	InsertDeleteInboxByNIK(ctx context.Context, nik string, idInbox int) (err error)
}
