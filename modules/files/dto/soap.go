package dto

type (
	ResUploadOdontogram struct {
		ImageUrl string `form:"imageUrl" binding:"required"`
		NoReg    string `form:"noReg"  binding:"required"`
	}

	ResponseFiles struct {
		Files    string `form:"files" binding:"required"`
		FileName string `form:"file_name" binding:"required"`
	}
)
