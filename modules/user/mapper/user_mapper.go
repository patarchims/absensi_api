package mapper

import (
	"absensi_api/modules/lib"
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
)

type UserMapperImpl struct{}

func NewUserMapperImple() entity.IUserMapper { return &UserMapperImpl{} }

func (a *UserMapperImpl) ToSendOTP(data user.OTPUser, email string, req dto.RegisterUser) (value dto.UserOTPStatus) {
	return dto.UserOTPStatus{
		Nik:     req.NIK,
		IDK:     req.IDK,
		KodeOtp: data.KodeOtp,
		Exp:     data.Exp,
		Email:   email,
	}

}

func (a *UserMapperImpl) ToUserResponse(data user.Users, token string, refreshToken string, pelayanan lib.KPelayanan) (value dto.UsersResponse) {
	if data.Filephoto == "" || data.Filephoto == "-" {
		data.Filephoto = "images/default_image.png"
	}

	return dto.UsersResponse{
		Nama:         data.Nama,
		KodePoli:     pelayanan.KdBag,
		Email:        data.Email,
		Nik:          data.Nik,
		NoHp:         data.NoHp,
		UserStatus:   data.UserStatus,
		UserId:       data.UserId,
		Token:        token,
		Bagian:       pelayanan.Bagian,
		Pelayanan:    pelayanan.Pelayanan,
		RefreshToken: refreshToken,
		Alamat:       data.Alamat,
		JenisKelamin: data.Jeniskelamin,
		Photo:        data.Filephoto,
		TglLahir:     data.Tgllahir.Format("2006-01-02"),
		Usia:         data.Usia,
		StatusKawin:  data.Status,
		TglMasuk:     data.Tglmasuk.String(),
		Agama:        data.Agama,
		Kota:         data.Kota,
	}
}
