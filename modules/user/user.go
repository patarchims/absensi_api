package user

import (
	"time"
)

type (
	UserStatus struct {
		Status string `json:"status"`
	}

	AlamatUser struct {
		Id         int     `json:"id"`
		UserNik    string  `json:"nikUser"`
		Alamat     string  `json:"alamat"`
		Keterangan string  `json:"keterangan"`
		Latt       float64 `json:"latt"`
		Long       float64 `json:"long"`
	}

	ProfilePasien struct {
		Id           string `json:"id"`
		Nik          string `json:"nik"`
		Nama         string `json:"nama"`
		Agama        string `json:"agama"`
		Jeniskelamin string `json:"jeniskelamin"`
		Email        string `json:"email"`
		Hp           string `json:"hp"`
	}

	Pasien struct {
		Id           string    `json:"id"`
		Nik          string    `json:"nik"`
		Nama         string    `json:"nama"`
		Hp           string    `json:"hp"`
		Agama        string    `json:"agama"`
		Jeniskelamin string    `json:"jenisKelamin"`
		Tempatlahir  string    `json:"tempatLahir"`
		Tgllahir     time.Time `json:"tglLahir"`
		Alamat       string    `json:"alamat"`
		Rtrw         string    `json:"rtRW"`
		Propinsi     string    `json:"provinsi"`
		Kelurahan    string    `json:"kelurahan"`
		Kecamatan    string    `json:"kecamatan"`
		Kabupaten    string    `json:"kabupaten"`
		Negara       string    `json:"negara"`
		Pekerjaan    string    `json:"pekerjaan"`
		Status       string    `json:"statusKawin"`
		Email        string    `json:"email"`
		LinkFoto     string    `json:"photo"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
	}

	UserModel struct {
		UidUser     string `json:"id_user"`
		Nik         string `json:"nik"`
		Password    string `json:"password"`
		IdDevice    string `json:"id_device"`
		NamaDevice  string `json:"nama_device"`
		TokenDevice string `json:"token_device"`
	}

	Users struct {
		IdUser   int    `json:"id"`
		Nik      string `json:"nik"`
		Password string `json:"password"`
		Status   string `json:"status"`
		IsActive string `json:"isActive"`
		Norm     string `json:"norm"`
		Alamat   int    `json:"alamat"`
	}

	Kemploye struct {
		Ktp            string `json:"nik"`
		Hp             string `json:"hp"`
		AlamatSekarang string `json:"alamat"`
		Filephoto      string `json:"photo"`
		Bagian         string `json:"bagian"`
		Nama           string `json:"nama"`
		Jeniskelamin   string `json:"jenisKelamin"`
		Tgllahir       string `json:"tglLahir"`
		Tempatlahir    string `json:"tempatLahir"`
		Kota           string `json:"kota"`
		Usia           string `json:"usia"`
		Agama          string `json:"agama"`
		Status         string `json:"statusKawin"`
		Email          string `json:"email"`
		Shift          string `json:"shift"`
		Token          string `json:"token"`
		RefreshToken   string `json:"refresh_token"`
	}

	KemployModel struct {
		Ktp               string            `gorm:"index" json:"ktp"`
		Hp                string            `json:"hp"`
		AlamatSekarang    string            `json:"alamat"`
		Filephoto         string            `json:"photo"`
		Bagian            string            `json:"bagian"`
		Nama              string            `json:"nama"`
		Jeniskelamin      string            `json:"jenis_kelamin"`
		Tgllahir          string            `json:"tgl_lahir"`
		Tempatlahir       string            `json:"tempat_lahir"`
		Kota              string            `json:"kota"`
		Usia              string            `json:"usia"`
		Agama             string            `json:"agama"`
		Status            string            `json:"status_kawin"`
		Email             string            `json:"email"`
		KodeLokasi        string            `gorm:"index" json:"kode_lokasi"`
		KantorCabangModel KantorCabangModel `gorm:"foreignKey:Kode;references:KodeLokasi" json:"lokasi"`
		Token             string            `json:"token"`
		RefreshToken      string            `json:"refresh_token"`
	}

	KantorCabangModel struct {
		Kode           string  `gorm:"primaryKey:Kode" json:"kode"`
		Nama           string  `json:"nama"`
		Alamat         string  `json:"alamat"`
		Lat            float64 `json:"lat"`
		Long           float64 `json:"long"`
		ToleransiJarak float64 `json:"toleransi_jarak"`
		JamKantor      string  `json:"jam_kantor"`
	}

	KodeOtp struct {
		Nik     string `json:"nik"`
		KodeOtp string `json:"kodeOtp"`
		Exp     int    `json:"exp"`
		Ket     string `json:"ket"`
	}

	ApiUser struct {
		ID         int    `json:"id"`
		Username   string `json:"username"`
		Ket        string `json:"ket"`
		Nama       string `json:"nama"`
		Status     string `json:"status"`
		Photo      string `json:"photo"`
		Norm       string `json:"norm"`
		Nik        string `json:"nik"`
		Bpjs       string `json:"bpjs"`
		Noka       string `json:"noka"`
		Jk         string `json:"jk"`
		Alamat     string `json:"alamat"`
		TglLahir   string `json:"tgl_lahir"`
		Hp         string `json:"hp"`
		Prov       string `json:"prov"`
		Kota       string `json:"kota"`
		Kel        string `json:"kel"`
		Rt         string `json:"rt"`
		Rw         string `json:"rw"`
		NamaBagian string `json:"bagian"`
		Shift      string `json:"shift"`
	}

	ShiftModel struct {
		Sift string `json:"shift"`
	}

	Absensi struct {
		IdUser    string `json:"id_user" bson:"id_user"`
		JamMasuk  string `json:"jam_masuk" bson:"jam_masuk"`
		JamKeluar string `json:"jam_keluar" bson:"jam_keluar"`
		Shift     string `json:"shift" bson:"shift"`
		Tanggal   string `json:"tanggal" bson:"tanggal"`
	}

	AbsesiModel struct {
		UidAbsensi string `json:"uid_abensi" bson:"uid_abensi"`
		UidUser    string `json:"uid_user" bson:"uid_user"`
		JamMasuk   string `json:"jam_masuk" bson:"jam_masuk"`
		JamKeluar  string `json:"jam_keluar" bson:"jam_keluar"`
		Tanggal    string `json:"tanggal"`
	}

	InstansiModel struct {
		NamaInstansi   string  `json:"nama_instansi"`
		Alamat         string  `json:"alamat"`
		Telp           string  `json:"telp"`
		Lat            float64 `json:"lat"`
		Long           float64 `json:"long"`
		P              string  `json:"pagi"`
		S              string  `json:"sore"`
		M              string  `json:"malam"`
		K              string  `json:"kantor"`
		Biaya          int     `json:"biaya"`
		ToleransiJarak int     `json:"toleransi_jarak"`
	}

	User struct {
		UserName     string `json:"username"`
		Photo        string `json:"photo"`
		Nama         string `json:"nama"`
		Status       string `json:"status"`
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
		Norm         string `json:"norm"`
		Nik          string `json:"nik"`
		Bpjs         string `json:"bpjs"`
		Noka         string `json:"noka"`
		Jk           string `json:"jk"`
		Alamat       string `json:"alamat"`
		TglLahir     string `json:"tgl_lahir"`
		Hp           string `json:"hp"`
		Prov         string `json:"prov"`
		Kota         string `json:"kota"`
		Kel          string `json:"kel"`
		Rt           string `json:"rt"`
		Rw           string `json:"rw"`
		NamaBagian   string `json:"bagian"`
		Shift        string `json:"shift"`
	}

	DebiturModel struct {
		Kode    string `json:"kode"`
		Debitur string `json:"debitur"`
		Alamat  string `json:"alamat"`
	}

	// Table OTP
	OTPUser struct {
		UidOtp  string `json:"uid_otp"`
		KodeOtp string `json:"kode_otp"`
		Nik     string `json:"nik"`
		Email   string `json:"email"`
	}
)

func (KantorCabangModel) TableName() string {
	return "kapal_acct.kodecabb"
}

func (AbsesiModel) TableName() string {
	return "vicore_absensi.tb_absensi"
}

func (ApiUser) TableName() string {
	return "vicore_api.user"
}

func (OTPUser) TableName() string {
	return "vicore_absensi.tb_otp"
}

func (UserModel) TableName() string {
	return "vicore_absensi.tb_user"
}

func (Absensi) TableName() string {
	return "vicore_api.absensi"
}

func (ProfilePasien) TableName() string {
	return "vicore_his.dprofilpasien"
}

func (Users) TableName() string {
	return "vicore_api.user"
}
func (KodeOtp) TableName() string {
	return "vicore_api.kode_otp"
}
func (Kemploye) TableName() string {
	return "vicore_hrd.kemployee"
}

func (KemployModel) TableName() string {
	return "vicore_hrd.kemployee"
}

func (Pasien) TableName() string {
	return "vicore_his.dprofilpasien"
}

func (AlamatUser) TableName() string {
	return "vicore_api.alamat"
}
