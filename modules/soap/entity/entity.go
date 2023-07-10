package entity

import (
	"absensi_api/modules/soap"
	"absensi_api/modules/soap/dto"
	"context"
	"reflect"
)

type SoapUseCase interface {
	InsertOdontogram(ctx context.Context, reg dto.RequestSaveOdontogram) (err error)
	DeleteOdontogram(ctx context.Context, req dto.RequestDeleteOdontogram) (err error)
	SaveAssementRawatJalanPerawat(ctx context.Context, req dto.RequestSaveAssementRawatJalanPerawat) (res soap.AssementRawatJalanPerawat, err error)
	GetKebutuhanEdukasi(ctx context.Context, noreg string) (res map[string]interface{}, err error)

	GetAssessRawatJalan(ctx context.Context, noRm string) (res map[string]interface{}, err error)
	SaveAssesRawatJalanDokter(ctx context.Context, userID string, req dto.RequestSaveAssementRawatJalanDokter) (data soap.DcpptOdontogram, err error)
	PublishImageOdontogram(ctx context.Context, req dto.RequestSavePublishOdontogram, imgFile string) (res soap.DcpptOdontogram, err error)
}

// UserRepository
type SoapRepository interface {
	SaveAnatomi(ctx context.Context, req dto.RequestSaveAnatomi, urlImage string, dpjp string) (res soap.Anatomi, err error)
	SaveSkrining(ctx context.Context, req dto.RequestSaveSkrining) (res soap.DcpptSoapPasien, err error)
	DetailSkrining(ctx context.Context, noreg string) (res soap.DcpptSoapPasien, err error)
	UpdateSkrining(ctx context.Context, req dto.RequestSaveSkrining) (res soap.DcpptSoapPasien, err error)
	GetSkrining(ctx context.Context, noreg string) (res soap.DcpptSoapPasien, err error)
	UpdateOdontogram(ctx context.Context, req dto.RequestSaveOdontogram) (res soap.DcpptSoapPasien, err error)
	DeleteOdontogram(ctx context.Context, req dto.RequestDeleteOdontogram) (res soap.DcpptSoapPasien, err error)

	// ASSESMENT RAWAT JALAN
	SearchDcpptSoapPasien(ctx context.Context, noReg string) (res soap.DcpptSoap, err error)
	GetAssementRawatJalanPerawat(ctx context.Context, noReg string) (res soap.AssementRawatJalanPerawat, err error)
	InsertDcpptSoapPasien(ctx context.Context, req dto.RequestSaveAssementRawatJalanPerawat) (res soap.AssementRawatJalanPerawat, err error)
	UpdateDcpptSoapPasien(ctx context.Context, req dto.RequestSaveAssementRawatJalanPerawat) (res soap.AssementRawatJalanPerawat, err error)

	// ODONTOGRAM
	GetOdontogram(ctx context.Context, noReg string) (res []soap.Odontograms, err error)
	InsertOndontogram(ctx context.Context, req dto.InsertOdontogram) (res soap.Odontograms, err error)
	GetRecordOdontogram(ctx context.Context, noReg string) (res soap.DcpptOdontogram, err error)

	// KEBUTUHAN EDUKASI
	GetKebutuhanEdukasi(ctx context.Context, noReg string) (res soap.KebEdukasi, err error)
	SaveAssesKebEdukasi(ctx context.Context, req dto.ReqKebEdukasi) (res soap.KebEdukasi, err error)
	InsertAssesRawatJalanDokter(ctx context.Context, userID string, req dto.RequestSaveAssementRawatJalanDokter) (res soap.DcpptOdontogram, err error)
	UpdateAssesRawatJalanDokter(ctx context.Context, req dto.RequestSaveAssementRawatJalanDokter) (res soap.DcpptOdontogram, err error)
	InsertImageOdontogram(ctx context.Context, req dto.RequestSavePublishOdontogram, imgFile string) (res soap.DcpptOdontogram, err error)
	UpdateImageOdontogram(ctx context.Context, req dto.RequestSavePublishOdontogram, imgFile string) (res soap.DcpptOdontogram, err error)
	GetAnamnesa(ctx context.Context, noreg string) (res soap.Anamnesa, err error)
	SaveAnamnesa(ctx context.Context, req dto.RequestSaveAnamnesa) (err error)
}

// Mapper
type SoapMapper interface {
	ToSkrining(data soap.DcpptSoapPasien) (value dto.RequestSaveSkrining)
	ToAssesRawatJalanPerawat(data soap.AssementRawatJalanPerawat) (value dto.ResponseAssesRawatJalanPerawat)
	ToOdontogramModel(data reflect.Value, tipe reflect.Type) (value []soap.Odontograms)
	ToOdontogramModel2(data reflect.Value, tipe reflect.Type) (value []soap.Odontograms2)

	ToPemeriksaanGigi(data soap.DcpptOdontogram) (value soap.AssesPemeriksaanGigi)
	ToRiwayat(data soap.DcpptOdontogram) (value soap.AssesRiwayat)
	ToDataMedik(data soap.DcpptOdontogram) (value soap.DataMedik)
	ToIntraOral(data soap.DcpptOdontogram) (value soap.IntraOral)

	// ASSEMENT EDUKASI
	ToKebEdukasi(data reflect.Value) (value []soap.ResAssKebEdukasi)
	KebEdukasi(data soap.KebEdukasi) (value dto.KebEdukasiRes)
	TujuanEdukasi(data soap.KebEdukasi) (value dto.TujuanRes)
	KemBelajar(data soap.KebEdukasi) (value dto.KempBelajarRes)
	MotivasiBelajar(data soap.KebEdukasi) (value dto.MotivasiBelajarRes)
	PilihanPasien(data soap.KebEdukasi) (value dto.PilihanPasienRes)
	ToHambatan(data soap.KebEdukasi) (value dto.HabatanPasienRes)
	ToIntervensi(data soap.KebEdukasi) (value dto.IntervensiRes)
	ToHasil(data soap.KebEdukasi) (value dto.HasilRes)
}
