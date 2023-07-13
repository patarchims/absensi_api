package dto

type (
	ReqLokasiCabang struct {
		Kodebooking string `json:"kodebooking" binding:"required"`
	}
)
