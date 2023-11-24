package dto

type (
	ResUploadOdontogram struct {
		ImageUrl string `form:"imageUrl" binding:"required"`
		NoReg    string `form:"noReg"  binding:"required"`
	}
)
