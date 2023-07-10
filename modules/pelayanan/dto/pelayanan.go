package dto

type (
	RequestPelayanan struct {
		Norm string `json:"norm"  binding:"required"`
	}
)
