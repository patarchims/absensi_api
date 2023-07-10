package dto

type (
	RequestCariDokter struct {
		KdPoli string `json:"kdpoli"  binding:"required"`
	}
)
