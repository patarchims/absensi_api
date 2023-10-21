package mapper

import (
	"absensi_api/modules/user"
	"absensi_api/modules/user/dto"
	"absensi_api/modules/user/entity"
)

type UserMapperImpl struct{}

func NewUserMapperImple() entity.IUserMapper { return &UserMapperImpl{} }

func (a *UserMapperImpl) ToUserModel(data user.ApiUser) (value user.User) {
	return user.User{
		UserName:   data.Username,
		Photo:      data.Photo,
		Nama:       data.Nama,
		Status:     data.Status,
		Norm:       data.Norm,
		Nik:        data.Nik,
		Noka:       data.Noka,
		Bpjs:       data.Bpjs,
		Alamat:     data.Alamat,
		Jk:         data.Jk,
		TglLahir:   data.TglLahir,
		Hp:         data.Hp,
		Prov:       data.Prov,
		Kota:       data.Kota,
		Kel:        data.Kel,
		Rt:         data.Rt,
		Rw:         data.Rw,
		NamaBagian: data.NamaBagian,
		Shift:      data.Shift,
	}
}

func (a *UserMapperImpl) ToSendOTP(data user.KodeOtp, userStatus string, email string, noHP string) (value dto.UserOTPStatus) {
	return dto.UserOTPStatus{
		Nik:        data.Nik,
		UserStatus: userStatus,
		KodeOtp:    data.KodeOtp,
		Exp:        data.Exp,
		Email:      email,
		NoHP:       noHP,
	}

}
func (a *UserMapperImpl) ToAbsensiResponseMapper(data user.AbsesiModel) (value dto.UserAbsensiResponse) {
	return dto.UserAbsensiResponse{
		JamKeluar: data.JamKeluar,
		JamMasuk:  data.JamMasuk,
		Tanggal:   data.Tanggal,
	}

}

func (a *UserMapperImpl) ToTokenUserResponse(data user.OTPUser, token string, refreshToken string) (value dto.TokenUserResponse) {

	return dto.TokenUserResponse{
		KodeOTP:      data.KodeOtp,
		Token:        token,
		RefreshToken: refreshToken,
	}

}

func (a *UserMapperImpl) ToTokenResponse(token string, refreshToken string) (value dto.TokenResponse) {

	return dto.TokenResponse{
		Token:        token,
		RefreshToken: refreshToken,
	}

}
