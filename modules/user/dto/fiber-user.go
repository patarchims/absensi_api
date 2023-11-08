package dto

type (
	RequestAbsensiMasukV2 struct {
		JamMasuk string `json:"jam_masuk"  validate:"required" bson:"jam_masuk"`
		Tanggal  string `json:"tanggal"  validate:"required" bson:"tanggal"`
	}

	// RequestLogin  With Devices
	RequestLoginWithDevicesV2 struct {
		Nik          string `json:"nik"  validate:"required" bson:"nik"`
		Password     string `json:"password"  validate:"required" bson:"password"`
		TokenDevices string `json:"token_device"  validate:"omitempty" bson:"token_device"`
	}

	RequesLoginWithDevicesV2 struct {
		Nik         string `json:"nik" binding:"required" bson:"nik"`
		Password    string `json:"password" binding:"required" bson:"password"`
		IDDevice    string `json:"iddevice" binding:"omitempty" bson:"iddevice"`
		NamaDevice  string `json:"namadevice" binding:"omitempty" bson:"namadevice"`
		TokenDevice string `json:"tokendevice" binding:"omitempty" bson:"tokendevice"`
	}

	RequestAbsensiKeluarV2 struct {
		JamKeluar string `json:"jam_keluar"  validate:"required" bson:"jam_keluar"`
		Tanggal   string `json:"tanggal"  validate:"required" bson:"tanggal"`
	}

	RequestHistoryAbsensiV2 struct {
		Bulan string `json:"bulan"  validate:"required" bson:"bulan"`
		Tahun string `json:"tahun"  validate:"required" bson:"tahun"`
	}

	ReqVerifyOTPV2 struct {
		KodeOTP string `json:"kode_otp"  validate:"required"`
	}

	ReqCreateAccountUserV2 struct {
		NewPassword     string `json:"new_password"  validate:"eqfield=ConfirmPassword,min=8"`
		ConfirmPassword string `json:"confirm_password"  validate:"required"`
		IdDevice        string `json:"id_device"  validate:"omitempty" bson:"id_device, omitempty"`
		NamaDevice      string `json:"nama_device"  validate:"omitempty" bson:"nama_device, omitempty"`
		TokenDevice     string `json:"token_device"  validate:"omitempty" bson:"token_device, omitempty"`
	}

	RequestRegiterUserV2 struct {
		Nik   string `json:"nik"  validate:"required" bson:"nik"`
		Nohp  string `json:"noHP"  validate:"omitempty" bson:"noHP, omitempty"`
		Email string `json:"email"  validate:"omitempty,email" bson:"email"`
	}

	ReqSaveAreaAbsensiV2 struct {
		KodeLokasi string `json:"kode_lokasi"  validate:"required"`
	}

	RequestAlamatUserV2 struct {
		Alamat     string  `json:"alamat"  validate:"required" bson:"alamat"`
		Keterangan string  `json:"keterangan"  validate:"required" bson:"keterangan"`
		Latt       float64 `json:"lat"  validate:"required" bson:"lat"`
		Long       float64 `json:"long"  validate:"required" bson:"long"`
	}

	RequestLupaPasswordV2 struct {
		Nik   string `json:"nik"  validate:"required" bson:"nik"`
		Email string `json:"email"  validate:"required" bson:"email"`
	}

	RequestCreateAccountV2 struct {
		Nik         string `json:"nik"  validate:"required" bson:"nik"`
		NewPassword string `json:"newPassword"  validate:"required" bson:"newPassword"`
		Nohp        string `json:"noHP"  validate:"omitempty" bson:"noHP, omitemty"`
		Email       string `json:"email"  validate:"omitempty,email" bson:"email"`
		UserStatus  string `json:"userStatus"  validate:"required" bson:"userStatus"`
	}

	RequestUpdatePasswordV2 struct {
		OldPassword string `json:"oldPassword"  validate:"required" bson:"oldPassword"`
		NewPassword string `json:"newPassword" validate:"required,min=2,max=100" bson:"newPassword"`
	}

	RequestDeleteAlamatV2 struct {
		ID int `json:"id_alamat"  validate:"required" bson:"id_alamat"`
	}

	ReqVerifikasiDataV2 struct {
		Nik   string `json:"nik"  validate:"required" bson:"nik"`
		Email string `json:"email"  validate:"required,email" bson:"email"`
	}

	RequestToken struct {
		Username string
		Token    string
	}
)
