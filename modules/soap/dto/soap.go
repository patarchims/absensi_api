package dto

import (
	"absensi_api/modules/soap"
	"mime/multipart"
)

type (
	ReqKebEdukasi struct {
		Edukasi         KebEdukasiRes      `json:"edukasi"`
		Hambatan        HabatanPasienRes   `json:"hambatan"`
		Hasil           HasilRes           `json:"hasil"`
		IntervensiRes   IntervensiRes      `json:"intervensi"`
		KempBelajar     KempBelajarRes     `json:"kemampuanBelajar"`
		MotivasiBelajar MotivasiBelajarRes `json:"motivasiBelajar"`
		NilaiPasien     PilihanPasienRes   `json:"nilaiPasien"`
		RencanaEdukasi  string             `json:"rencanaEdukasi"`
		AsseEduJam      string             `json:"aseseduJam"`
		AsseEduTgl      string             `json:"aseseduTgl"`
		AsseEduUser     string             `json:"aseseduUser"`
		NoReg           string             `json:"noReg" binding:"required"`
		Tujuan          TujuanRes          `json:"tujuan"`
	}

	ReqSaveRawatJalanDokter struct {
	}

	KebEdukasiRes struct {
		KebEdu1        string `json:"kebEdu1"`
		KebEdu2        string `json:"kebEdu2"`
		KebEdu3        string `json:"kebEdu3"`
		KebEdu4        string `json:"kebEdu4"`
		KebEdu5        string `json:"kebEdu5"`
		KebEdu6        string `json:"kebEdu6"`
		KebEdu7        string `json:"kebEdu7"`
		KebEdu8        string `json:"kebEdu8"`
		KebEdu9        string `json:"kebEdu9"`
		KebEdu10       string `json:"kebEdu10"`
		KebEdu11       string `json:"kebEdu11"`
		KebEdu11Detail string `json:"kebEdu11Detail"`
	}

	TujuanRes struct {
		Tujuan1 string `json:"tujuan1"`
		Tujuan2 string `json:"tujuan2"`
	}

	MotivasiBelajarRes struct {
		MotivasiBel1 string `json:"motivasiBelajar1"`
		MotivasiBel2 string `json:"motivasiBelajar2"`
		MotivasiBel3 string `json:"motivasiBelajar3"`
	}

	KempBelajarRes struct {
		KempBelajar1 string `json:"kempBelajar1"`
		KempBelajar2 string `json:"kempBelajar2"`
		KempBelajar3 string `json:"kempBelajar3"`
	}

	PilihanPasienRes struct {
		NilaiPasien1       string `json:"nilaiPasien1"`
		NilaiPasien2       string `json:"nilaiPasien2"`
		NilaiPasien3       string `json:"nilaiPasien3"`
		NilaiPasien4       string `json:"nilaiPasien4"`
		NilaiPasien5       string `json:"nilaiPasien5"`
		NilaiPasien6       string `json:"nilaiPasien6"`
		NilaiPasien6Detail string `json:"nilaiPasien6Detail"`
	}

	HabatanPasienRes struct {
		Hambatan1       string `json:"hambatan1"`
		Hambatan2       string `json:"hambatan2"`
		Hambatan3       string `json:"hambatan3"`
		Hambatan4       string `json:"hambatan4"`
		Hambatan5       string `json:"hambatan5"`
		Hambatan6       string `json:"hambatan6"`
		Hambatan7       string `json:"hambatan7"`
		Hambatan8       string `json:"hambatan8"`
		Hambatan9       string `json:"hambatan9"`
		Hambatan9Detail string `json:"hambatan9Detail"`
	}

	HasilRes struct {
		Hasil1 string `json:"hasil1"`
		Hasil2 string `json:"hasil2"`
	}

	ResUploadOdontogram struct {
		ImageUrl string `form:"imageUrl" binding:"required"`
		NoReg    string `form:"noReg"  binding:"required"`
	}

	IntervensiRes struct {
		Intervensi1 string `json:"intervensi1"`
		Intervensi2 string `json:"intervensi2"`
		Intervensi3 string `json:"intervensi3"`
		Intervensi4 string `json:"intervensi4"`
		Intervensi5 string `json:"intervensi5"`
	}

	RequestGetData struct {
		NoReg string `json:"noReg" binding:"required" bson:"noReg"`
	}

	InsertOdontogram struct {
		NoReg      string `json:"noReg" binding:"required" bson:"noReg"`
		Number     int    `json:"number" binding:"required" bson:"number"`
		Assets     string `json:"assets" binding:"required" bson:"assets"`
		Keterangan string `json:"keterangan" binding:"required" bson:"keterangan"`
	}

	InsertDiagnosa struct {
		NoReg      string `json:"noReg" binding:"required" bson:"noReg"`
		Number     int    `json:"number" binding:"required" bson:"number"`
		Assets     string `json:"assets" binding:"required" bson:"assets"`
		Keterangan string `json:"keterangan" binding:"required" bson:"keterangan"`
	}

	RequestSaveAnamnesa struct {
		NoReg                      string `json:"noReg" binding:"required" bson:"noReg"`
		AsesmedKeluhUtama          string `json:"keluhUtama" binding:"omitempty" bson:"keluhUtama"`
		AsesmedJenpel              string `json:"jenisPelayanan"  binding:"omitempty"  bson:"jenisPelayanan"`
		AsesmenRwtSkrg             string `json:"rwtSekarang"  binding:"omitempty"  bson:"rwtSekarang"`
		AsesmenRwtDulu             string `json:"rwtDulu"  binding:"omitempty"  bson:"rwtDulu"`
		AsesmenRwtObat             string `json:"rwtObat"  binding:"omitempty"  bson:"rwtObat"`
		AsesmenRwtPenyKlrg         string `json:"rwtPenyKeluarga"  binding:"omitempty"  bson:"rwtPenyKeluarga"`
		AsesmenRwtPenyAlergi       string `json:"rwtPenyAlergi"  binding:"omitempty"  bson:"rwtPenyAlergi"`
		AsesmenRwtPenyAlergiDetail string `json:"rwtPenyAlergiDetail"  binding:"omitempty"  bson:"rwtPenyAlergiDetail"`
		AsesmenKhusPemGigi1        string `json:"khusPemGigi1"  binding:"omitempty"  bson:"khusPemGigi1"`
		AsesmenKhusPemGigi2        string `json:"khusPemGigi2"  binding:"omitempty"  bson:"khusPemGigi2"`
		AsesmenKhusPemGigi3        string `json:"khusPemGigi3"  binding:"omitempty"  bson:"khusPemGigi3"`
		AsesmenKhusPemGigi4        string `json:"khusPemGigi4"  binding:"omitempty"  bson:"khusPemGigi4"`
		AsesmenKhusPemGigi5        string `json:"khusPemGigi5"  binding:"omitempty"  bson:"khusPemGigi5"`
		AsesmenKhusPemGigi5Detail  string `json:"khusPemGigi5Detail"  binding:"omitempty"  bson:"khusPemGigi5Detail"`
	}

	RequestSaveAnatomi struct {
		Nama       string                `form:"nama" bson:"nama" binding:"required"`
		Norm       string                `form:"norm" bson:"norm" binding:"required"`
		Keterangan string                `form:"keterangan" bson:"keterangan"  binding:"required"`
		File       *multipart.FileHeader `form:"imageUrl" bson:"imageUrl"`
	}

	RequstSaveImageOdontogram struct {
		File  *multipart.FileHeader `form:"imageUrl" binding:"required" bson:"imageUrl"`
		NoReg string                `form:"noReg"  binding:"required" bson:"noReg"`
	}

	RequestSavePublishOdontogram struct {
		File     *multipart.FileHeader `form:"imageUrl" binding:"required"  bson:"imageUrl"`
		NoReg    string                `form:"noReg"  binding:"required" bson:"noReg"`
		KdBagian string                `form:"kdBagian" bson:"kdBagian"`
	}

	RequestSaveOdontogram struct {
		NoReg      string `json:"noReg" binding:"required" bson:"noReg"`
		NoGigi     string `json:"noGigi" binding:"required" bson:"noGigi"`
		Keterangan string `json:"keterangan" binding:"required" bson:"keterangan"`
	}

	RequestDeleteOdontogram struct {
		NoReg  string `json:"noReg" binding:"required" bson:"noReg"`
		NoGigi string `json:"noGigi" binding:"required" bson:"noGigi"`
	}

	RequestSaveAssementRawatJalanDokter struct {
		soap.DataMedik            `json:"dataMedik" bson:"dataMedik"`
		soap.IntraOral            `json:"intraOral" bson:"intaOral"`
		soap.AssesPemeriksaanGigi `json:"pemeriksaanGigi" bson:"pemeriksaanGigi"`
		soap.AssesRiwayat         `json:"riwayat" bson:"riwayat"`
		NoReg                     string `json:"noReg" binding:"required" bson:"noReg"`
		KdBagian                  string `json:"kdBagian" bson:"kdBagian"`
		KeluhanUtama              string `json:"kelUtama" bson:"kelUtama"`
		Pelayanan                 string `json:"pelayanan" bson:"pelayanan"`
	}

	RequestSaveAssementRawatJalanPerawat struct {
		KodeBagian               string `json:"kdBagian" binding:"omitempty" bson:"kdBagian"`
		NoReg                    string `json:"noReg" binding:"required" bson:"noReg"`
		KelUtama                 string `json:"kelUtama" binding:"omitempty" bson:"kelUtama"`
		RiwayatPenyakit          string `json:"riwayatPenyakit" binding:"omitempty" bson:"riwayatPenyakit"`
		RiwayatPenyakitDetail    string `json:"riwayatPenyakitDetail" binding:"omitempty" bson:"RiwayatPenyakitDetail"`
		RiwayatObat              string `json:"riwayatObat" binding:"omitempty" bson:"riwayatObat"`
		RiwayatSaatDirumah       string `json:"riwayatSaatDirumah" binding:"omitempty" bson:"riwayatSaatDirumah"`
		RiwayatObatDetail        string `json:"riwayatObatDetail" binding:"omitempty" bson:"riwayatObatDetail"`
		TekananDarah             string `json:"tekananDarah" binding:"omitempty" bson:"tekananDarah"`
		Nadi                     string `json:"nadi" binding:"omitempty" bson:"nadi"`
		Suhu                     string `json:"suhu" binding:"omitempty" bson:"suhu"`
		Pernapasan               string `json:"pernapasan" binding:"omitempty" bson:"pernapasan"`
		BeratBadan               string `json:"beratBadan" binding:"omitempty" bson:"beratBadan"`
		TinggiBadan              string `json:"tinggiBadan" binding:"omitempty" bson:"tinggiBadan"`
		SkriningNyeri            string `json:"skriningNyeri" binding:"omitempty" bson:"skriningNyeri"`
		Psikologis               string `json:"psikologis" binding:"omitempty" bson:"psikologis"`
		PsikologisDetail         string `json:"psikologisDetail" binding:"omitempty" bson:"psikologisDetail"`
		Fungsional               string `json:"fungsional" binding:"omitempty" bson:"fungsional"`
		FungsionalDetail         string `json:"fungsionalDetail" binding:"omitempty" bson:"fungsionalDetail"`
		AseskepRj1               string `json:"aseskepRj1" binding:"omitempty" bson:"AseskepRj1"`
		AseskepRj2               string `json:"aseskepRj2" binding:"omitempty" bson:"AseskepRj2"`
		AseskepHasilKajiRj       string `json:"aseskepHasilKajiRj" binding:"omitempty" bson:"aseskepHasilKajiRj"`
		AseskepHslKajiRjTind     string `json:"aseskepHslKajiRjTind" binding:"omitempty" bson:"aseskepHasilKajiRjTindakan"`
		AseskepNyeri             string `json:"aseskepNyeri" binding:"omitempty" bson:"aseskepNyeri"`
		AseskepHasilKajiRjDetail string `json:"aseskepHasilKajiRjDetail" binding:"omitempty" bson:"aseskepHasilKajiRjDetail"`
		AseskepPulang1           string `json:"aseskepPulang1" binding:"omitempty" bson:"aseskepPulang1"`
		AseskepPulang1Detail     string `json:"aseskepPulang1Detail" binding:"omitempty" bson:"aseskepPulang1Detail"`
		AseskepPulang2           string `json:"aseskepPulang2" binding:"omitempty" bson:"aseskepPulang2"`
		AseskepPulang2Detail     string `json:"aseskepPulang2Detail" binding:"omitempty" bson:"aseskepPulang2Detail"`
		AseskepPulang3           string `json:"aseskepPulang3" binding:"omitempty" bson:"aseskepPulang3"`
		AseskepPulang3Detail     string `json:"aseskepPulang3Detail" binding:"omitempty" bson:"aseskepPulang3Detail"`
		MasalahKeperawatan       string `json:"masalahKeperawatan" binding:"omitempty" bson:"masalahKeperawatan"`
		RencanaKeperawatan       string `json:"rencanaKeperawatan" binding:"omitempty" bson:"rencanaKeperawatan"`
	}

	RequestGetSkrining struct {
		NoReg string `json:"noReg" binding:"required" bson:"noReg"`
	}

	RequestSaveSkrining struct {
		KodeBagian string `json:"kdBagian" binding:"required" bson:"kdBagian"`
		NoReg      string `json:"noReg" binding:"required" bson:"noReg"`
		K1         string `json:"k1" binding:"omitempty" bson:"k1"`
		K2         string `json:"k2" binding:"omitempty" bson:"k2"`
		K3         string `json:"k3" binding:"omitempty" bson:"k3"`
		K4         string `json:"k4" binding:"omitempty" bson:"k4"`
		K5         string `json:"k5" binding:"omitempty" bson:"k5"`
		K6         string `json:"k6" binding:"omitempty" bson:"k6"`
		KF1        string `json:"KF1" binding:"omitempty" bson:"KF1"`
		KF2        string `json:"KF2" binding:"omitempty" bson:"KF2"`
		KF3        string `json:"KF3" binding:"omitempty" bson:"KF3"`
		KF4        string `json:"KF4" binding:"omitempty" bson:"KF4"`
		B1         string `json:"B1" binding:"omitempty" bson:"B1"`
		B2         string `json:"B2" binding:"omitempty" bson:"B2"`
		RJ         string `json:"RJ" binding:"required" bson:"RJ"`
		IV1        string `json:"IV1" binding:"omitempty" bson:"IV1"`
		IV2        string `json:"IV2" binding:"omitempty" bson:"IV2"`
		IV3        string `json:"IV3" binding:"omitempty" bson:"IV3"`
		IV4        string `json:"IV4" binding:"omitempty" bson:"IV4"`
		User       string `json:"user" bson:"user"`
		Tanggal    string `json:"tanggal" bson:"tanggal"`
		Jam        string `json:"jam" bson:"jam"`
	}

	ResponseAssesRawatJalanPerawat struct {
		KelUtama                     string `json:"kelUtama" bson:"kelUtama"`
		RiwayatPenyakit              string `json:"riwayatPenyakit" bson:"riwayatPenyakit"`
		RiwayatObat                  string `json:"riwayatObat" bson:"riwayatObat"`
		RiwayatObatDetail            string `json:"riwayatObatDetail" bson:"riwayatObatDetail"`
		TekananDarah                 string `json:"tekananDarah" bson:"tekananDarah"`
		Nadi                         string `json:"nadi" bson:"nadi"`
		Suhu                         string `json:"suhu" bson:"suhu"`
		Pernapasan                   string `json:"pernapasan" bson:"pernapasan"`
		BeratBadan                   string `json:"beratBadan" bson:"beratBadan"`
		TinggiBadan                  string `json:"tinggiBadan" bson:"tinggiBadan"`
		Fungsional                   string `json:"fungsional" bson:"fungsional"`
		FungsionalDetail             string `json:"fungsionalDetail" bson:"fungsionalDetail"`
		ResikoJatuh1                 string `json:"resikoJatuh1" bson:"resikoJatuh1"`
		ResikoJatuh2                 string `json:"resikoJatuh2" bson:"resikoJatuh2"`
		HasilKajiResikoJatuh         string `json:"hasilKajiResikoJatuh" bson:"hasilKajiResikoJatuh"`
		HasilKajiResikoJatuhTindakan string `json:"hasilKajiResikoJatuhTindakan" bson:"hasilKajiResikoJatuhTindakan"`
		Nyeri                        string `json:"nyeri" bson:"nyeri"`
		Psikologis                   string `json:"psikologis" bson:"psikologis"`
		PsikologisDetail             string `json:"psikologisDetail" bson:"psikologisDetail"`
		Pulang1                      string `json:"pulang1" bson:"pulang1"`
		Pulang1Detail                string `json:"pulang1Detail" bson:"pulang1Detail"`
		Pulang2                      string `json:"pulang2" bson:"pulang2"`
		Pulang2Detail                string `json:"pulang2Detail" bson:"pulang2Detail"`
		Pulang3                      string `json:"pulang3" bson:"pulang3"`
		Pulang3Detail                string `json:"pulang3Detail" bson:"pulang3Detail"`
		MasalahKeperawatan           string `json:"masalahKeperawatan" bson:"masalahKeperawatan"`
		RencanaKeperawatan           string `json:"rencanaKeperawatan" bson:"rencanaKeperawatan"`
		AseskepUser                  string `json:"aseskepUser" bson:"aseskepUser"`
		AseskepTgl                   string `json:"aseskepTgl" bson:"aseskepTgl"`
		AseskepJam                   string `json:"aseskepJam" bson:"aseskepJam"`
	}
)
