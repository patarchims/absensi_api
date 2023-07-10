package repository

import (
	"absensi_api/modules/obrolan"
	"absensi_api/modules/obrolan/dto"
	"absensi_api/modules/obrolan/entity"
	"context"
	"log"
	"time"

	"github.com/morkid/paginate"
	"gorm.io/gorm"
)

type obrolanRepository struct {
	DB *gorm.DB
}

func ObrolanRepository(db *gorm.DB) entity.OborolanRepository {
	return &obrolanRepository{
		DB: db,
	}
}

func (or *obrolanRepository) SaveMessage(ctx context.Context, req dto.RequestObrolan) (er error) {
	timeNow := time.Now().Unix()
	message := obrolan.PesanObrolan{Kepada: "RS FATIMA", Dari: req.From, Pesan: req.Text, TimeEpoch: int(timeNow)}
	result := or.DB.Create(&message)

	if result.Error != nil {
		return result.Error
	}

	return nil

}

func (or *obrolanRepository) SaveObrolan(ctx context.Context, req dto.Request) (er error) {
	timeNow := time.Now().Unix()
	message := obrolan.PesanObrolan{Kepada: req.To, Dari: req.From, Pesan: req.Message, TimeEpoch: int(timeNow)}
	result := or.DB.Create(&message)

	if result.Error != nil {
		return result.Error
	}

	return nil
}

func (or *obrolanRepository) GetDataObrolan(ctx context.Context, nik string) (obrolan []obrolan.PesanObrolan, err error) {
	query := `
		SELECT * FROM vicore_api.pesan_obrolan 
		WHERE dari=? OR kepada=?  ORDER BY id_pesan
	`
	// JUMLAH
	result := or.DB.WithContext(ctx).Raw(query, nik, nik).Scan(&obrolan)
	if result.Error != nil {
		log.Println(ctx, "[Error Query]", err)
		return obrolan, err
	}

	return obrolan, nil

}

func (or *obrolanRepository) GetInboxWithReadBy(ctx context.Context, nik string) (value []obrolan.Inbox, err error) {
	var inbox []obrolan.Inbox

	ersr := or.DB.Where("kepada = ?", "All").Or("kepada = ?", nik).Preload("InboxDeleteBy", "nik = ?", nik).Preload("InboxReadBy", "nik = ?", nik).Order("inbox.id DESC").Find(&inbox).Error

	if ersr != nil {
		return inbox, err
	}

	return inbox, nil
}

func (or *obrolanRepository) InsertInboxByNik(ctx context.Context, nik string, idInbox int) (err error) {
	data := obrolan.InboxReadBy{InboxID: idInbox, Nik: nik}
	result := or.DB.Create(&data)

	if result.RowsAffected > 0 {
		return nil
	} else {
		return result.Error
	}

}

func (or *obrolanRepository) InsertDeleteInboxByNIK(ctx context.Context, nik string, idInbox int) (err error) {
	data := obrolan.InboxDeleteBy{InboxID: idInbox, Nik: nik}
	result := or.DB.Create(&data)

	if result.RowsAffected > 0 {
		return nil
	} else {
		return result.Error
	}
}

func (or *obrolanRepository) GetAllInbox(ctx context.Context, nik string) (value []obrolan.Inbox, err error) {
	query := `
		SELECT * FROM vicore_api.inbox
		WHERE kepada=? OR kepada=?  ORDER BY time_epoch DESC
	`
	// JUMLAH
	result := or.DB.WithContext(ctx).Raw(query, nik, "ALL").Scan(&value)
	if result.Error != nil {
		log.Println(ctx, "[Error Query]", err)
		return value, err
	}

	return value, nil

}

func (or *obrolanRepository) GetInboxWithPagination(ctx context.Context) (value paginate.Page) {
	pg := paginate.New()
	model := or.DB.Model(&obrolan.Inbox{})

	return pg.Response(model, ctx, []obrolan.Inbox{})
}
