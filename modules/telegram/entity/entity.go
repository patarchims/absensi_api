package entity

import "absensi_api/modules/telegram"

type TelegramUseCase interface {
	SendMessage(url string, message telegram.Message) error
}
