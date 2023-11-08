package dto

type (
	RequesLogintHeader struct {
		Username string `header:"x-username" binding:"required" bson:"x-username"`
		Password string `header:"x-password" binding:"required" bson:"x-password"`
	}

	RequesLoginByNIKtHeader struct {
		Nik      string `header:"x-nik" binding:"required" bson:"x-nik"`
		Password string `header:"x-password" binding:"required" bson:"x-password"`
	}

	TokenUserResponse struct {
		KodeOTP      string `json:"kode_otp" bson:"nik"`
		Token        string `json:"token" bson:"token"`
		RefreshToken string `json:"refresh_token" bson:"refresh_token"`
	}

	TokenResponse struct {
		Token        string `json:"token" bson:"token"`
		RefreshToken string `json:"refresh_token" bson:"refresh_token"`
	}

	// RequestLogin  With Devices
	RequestLoginWithDevices struct {
		Nik          string `json:"nik"  binding:"required" bson:"nik"`
		Password     string `json:"password"  binding:"required" bson:"password"`
		TokenDevices string `json:"token_device"  binding:"omitempty" bson:"token_device"`
	}

	RequesLoginWithDevices struct {
		Nik         string `header:"x-nik" binding:"required" bson:"x-nik"`
		Password    string `header:"x-password" binding:"required" bson:"x-password"`
		IDDevice    string `header:"x-iddevice" binding:"omitempty" bson:"x-iddevice"`
		NamaDevice  string `header:"x-namadevice" binding:"omitempty" bson:"x-namadevice"`
		TokenDevice string `header:"x-tokendevice" binding:"omitempty" bson:"x-tokendevice"`
	}

	RequestLupaPassword struct {
		Nik   string `json:"nik"  binding:"required" bson:"nik"`
		Email string `json:"email"  binding:"required" bson:"email"`
	}

	RequestCekTokenHeader struct {
		Token string `header:"x-token" binding:"required" bson:"x-token"`
	}

	RequestOTPVerifikasi struct {
		Nik     string `json:"nik"  binding:"required" bson:"nik"`
		KodeOTP string `json:"kodeOTP"  binding:"required" bson:"kodeOTP"`
	}

	RequestCreateAccount struct {
		Nik         string `json:"nik"  binding:"required" bson:"nik"`
		NewPassword string `json:"newPassword"  binding:"required" bson:"newPassword"`
		Nohp        string `json:"noHP"  binding:"omitempty" bson:"noHP, omitemty"`
		Email       string `json:"email"  binding:"omitempty,email" bson:"email"`
		UserStatus  string `json:"userStatus"  binding:"required" bson:"userStatus"`
	}

	RequestRegiterUser struct {
		Nik   string `json:"nik"  binding:"required" bson:"nik"`
		Nohp  string `json:"noHP"  binding:"omitempty" bson:"noHP, omitempty"`
		Email string `json:"email"  binding:"omitempty,email" bson:"email"`
	}

	ReqVerifyOTP struct {
		KodeOTP string `json:"kode_otp"  binding:"required"`
	}

	ReqSaveAreaAbsensi struct {
		KodeLokasi string `json:"kode_lokasi"  binding:"required"`
	}

	ReqCreateAccountUser struct {
		NewPassword     string `json:"new_password"  binding:"eqfield=ConfirmPassword,min=8"`
		ConfirmPassword string `json:"confirm_password"  binding:"required"`
		IdDevice        string `json:"id_device"  binding:"omitempty" bson:"id_device, omitempty"`
		NamaDevice      string `json:"nama_device"  binding:"omitempty" bson:"nama_device, omitempty"`
		TokenDevice     string `json:"token_device"  binding:"omitempty" bson:"token_device, omitempty"`
	}

	ReqVerifikasiData struct {
		Nik   string `json:"nik"  binding:"required" bson:"nik"`
		Email string `json:"email"  binding:"required, email" bson:"email"`
	}

	RequsetResendOTP struct {
		Nik   string `json:"nik"  binding:"required" bson:"nik"`
		Nohp  string `json:"noHP"  binding:"omitempty" bson:"noHP"`
		Email string `json:"email"  binding:"omitempty,email" bson:"email, omitempty"`
	}

	RequestCariPasien struct {
		Nik string `json:"nik"  binding:"required" bson:"nik"`
	}

	RequestHistoryAbsensi struct {
		Bulan string `json:"bulan"  binding:"required" bson:"bulan"`
		Tahun string `json:"tahun"  binding:"required" bson:"tahun"`
	}

	RequestUpdatePassword struct {
		OldPassword string `json:"oldPassword"  binding:"required" bson:"oldPassword"`
		NewPassword string `json:"newPassword" validate:"required,min=2,max=100" bson:"newPassword"`
	}

	CreateNewPasswordByNIK struct {
		NewPassword string `json:"newPassword"  binding:"required" bson:"newPassword"`
		Nik         string `json:"nik"  binding:"required" bson:"nik"`
	}

	RequestAbsenMasuk struct {
		JamMasuk string `json:"jam_masuk"  binding:"required" bson:"jam_masuk"`
		Shift    string `json:"shift"  binding:"required" bson:"shft"`
		Tanggal  string `json:"tanggal"  binding:"required" bson:"tanggal"`
	}

	RequestAbsensiMasuk struct {
		JamMasuk string `json:"jam_masuk"  binding:"required" bson:"jam_masuk"`
		Tanggal  string `json:"tanggal"  binding:"required" bson:"tanggal"`
	}

	RequestAbsensiKeluar struct {
		JamKeluar string `json:"jam_keluar"  binding:"required" bson:"jam_keluar"`
		Tanggal   string `json:"tanggal"  binding:"required" bson:"tanggal"`
	}

	RequestAbsenKeluar struct {
		JamKeluar string `json:"jam_keluar"  binding:"required" bson:"jam_keluar"`
		Shift     string `json:"shift"  binding:"required" bson:"shift"`
		Tanggal   string `json:"tanggal"  binding:"required" bson:"tanggal"`
	}

	RequestUpdateProfil struct {
		Nama         string `json:"nama"  binding:"required" bson:"nama"`
		JenisKelamin string `json:"jenisKelamin"  binding:"required" bson:"jenisKelamin"`
		Alamat       string `json:"alamat"  binding:"omitempty" bson:"alamat"`
		TglLahir     string `json:"tglLahir"  binding:"omitempty" bson:"tglLahir"`
		Hp           string `json:"hp"  binding:"omitempty" bson:"hp"`
		Prov         string `json:"provinsi"  binding:"omitempty" bson:"provinsi"`
		Kec          string `json:"kecamatan"  binding:"omitempty" bson:"kecamatan"`
		Kel          string `json:"kelurahan"  binding:"omitempty" bson:"kelurahan"`
		Kab          string `json:"kabupaten"  binding:"omitempty" bson:"kabupaten"`
		RtRw         string `json:"rtRW" binding:"omitempty" bson:"rtRw"`
	}

	UserAbsensiResponse struct {
		JamKeluar string `json:"jam_keluar"  binding:"required" bson:"jam_keluar"`
		JamMasuk  string `json:"jam_masuk"  binding:"required" bson:"jam_masuk"`
		Tanggal   string `json:"tanggal"  binding:"required" bson:"tanggal"`
	}

	UserOTPStatus struct {
		Nik        string `json:"nik" bson:"nik"`
		Email      string `json:"email" bson:"email"`
		NoHP       string `json:"noHP" bson:"noHP"`
		UserStatus string `json:"userStatus" bson:"userStatus"`
		KodeOtp    string `json:"kodeOtp" bson:"kodeOtp"`
		Exp        int    `json:"exp" bson:"exp"`
	}

	RequestAlamatUser struct {
		Alamat     string  `json:"alamat"  binding:"required" bson:"alamat"`
		Keterangan string  `json:"keterangan"  binding:"required" bson:"keterangan"`
		Latt       float64 `json:"lat"  binding:"required" bson:"lat"`
		Long       float64 `json:"long"  binding:"required" bson:"long"`
	}

	RequestDeleteAlamat struct {
		ID int `json:"id_alamat"  binding:"required" bson:"id_alamat"`
	}
)
