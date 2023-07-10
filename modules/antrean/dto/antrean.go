package dto

type (
	RequestNorm struct {
		NoRM string `json:"no_rm"  binding:"required"`
	}
)
