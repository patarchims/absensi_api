package soap

import "time"

type (
	Odontogram struct {
		KdBagian string `json:"kdBagian"`
		Noreg    string `json:"noreg"`
	}

	ResAssKebEdukasi struct {
		Name string `json:"name"`
	}

	Odontograms struct {
		Number     int    `json:"number"`
		Assets     string `json:"assets"`
		Keterangan string `json:"keterangan"`
	}

	Odontograms2 struct {
		Number     int    `json:"number"`
		Keterangan string `json:"keterangan"`
	}

	KebEdukasi struct {
		AseseduKe1            string
		AseseduKe2            string
		AseseduKe3            string
		AseseduKe4            string
		AseseduKe5            string
		AseseduKe6            string
		AseseduKe7            string
		AseseduKe8            string
		AseseduKe9            string
		AseseduKe10           string
		AseseduKe11           string
		AseseduKe11Detail     string
		AseseduTu1            string
		AseseduTu2            string
		AseseduKb1            string
		AseseduKb2            string
		AseseduKb3            string
		AseseduMb1            string
		AseseduMb2            string
		AseseduMb3            string
		AseseduNp1            string
		AseseduNp2            string
		AseseduNp3            string
		AseseduNp4            string
		AseseduNp5            string
		AseseduNp6            string
		AseseduNp6Detail      string
		AseseduHa1            string
		AseseduHa2            string
		AseseduHa3            string
		AseseduHa4            string
		AseseduHa5            string
		AseseduHa6            string
		AseseduHa7            string
		AseseduHa8            string
		AseseduHa9            string
		AseseduHa9Detail      string
		AseseduIn1            string
		AseseduIn2            string
		AseseduIn3            string
		AseseduIn4            string
		AseseduIn5            string
		AseseduMet1           string
		AseseduMet2           string
		AseseduMet3           string
		AseseduMet4           string
		AseseduMet4Detail     string
		AseseduHasil1         string
		AseseduHasil2         string
		AseseduRencanaEdukasi string
		AseseduTgl            time.Time
		AseseduJam            string
		AseseduUser           string
	}

	AssesPemeriksaanGigi struct {
		AsesmedKhusPemGigi1       string `json:"pemGigi1"`
		AsesmedKhusPemGigi2       string `json:"pemGigi2"`
		AsesmedKhusPemGigi3       string `json:"pemGigi3"`
		AsesmedKhusPemGigi4       string `json:"pemGigi4"`
		AsesmedKhusPemGigi5       string `json:"pemGigi5"`
		AsesmedKhusPemGigi5Detail string `json:"pemGigi5Detail"`
	}

	AssesRiwayat struct {
		AsesmedRwytSkrg         string `json:"riwayatSekarang"`
		AsesmedRwytDulu         string `json:"riwayatDulu"`
		AsesmedRwytObat         string `json:"riwayatObat"`
		AsesmedRwytPenyKlrg     string `json:"riwayatPenyakitKlrg"`
		AsesmedRwytAlergi       string `json:"riwayatAlergi"`
		AsesmedRwytAlergiDetail string `json:"riwayatAlergiDetail"`
	}

	DataMedik struct {
		AsesmedGolDarah          string `json:"golDarah"`
		AsesmedTd                string `json:"tdDarah"`
		AsesmedTdDetail          string `json:"tdDarahDetail"`
		AsesmedPenyJantung       string `json:"penyJantung"`
		AsesmedPenyJantungDetail string `json:"penyJantungDetail"`
		AsesmedDiabet            string `json:"diabet"`
		AsesmedDiabetDetail      string `json:"diabetDetail"`
		AsesmedHaemop            string `json:"haemop"`
		AsesmedHaemopDetail      string `json:"haemopDetail"`
		AsesmedHepat             string `json:"hepatitis"`
		AsesmedHepatDetail       string `json:"hepatitisDetail"`
		AsesmedPenyLain          string `json:"penyLain"`
		AsesmedPenyLainDetail    string `json:"penyLainDetail"`
		AsesmedAlergiObat        string `json:"alergiObat"`
		AsesmedAlergiObatDetail  string `json:"alergiObatDetail"`
		AsesmedAlergiMknan       string `json:"alergiMakanan"`
		AsesmedAlergiMknanDetail string `json:"alergiMakananDetail"`
		AsesmedKebiasaanBuruk    string `json:"kebiasaanBuruk"`
	}

	IntraOral struct {
		// Data Intra Oral
		AsesmedKhusOkAnterior        string `json:"aterior"`
		AsesmedKhusOkPosterior       string `json:"posterior"`
		AsesmedKhusOkMolar           string `json:"hubMoral"`
		AsesmedKhusPalatum           string `json:"palatum"`
		AsesmedKhusTorusP            string `json:"torusPalatinus"`
		AsesmedKhusTorusM            string `json:"torusMandibulari"`
		AsesmedKhusTorusMDetail      string `json:"torusMandibulariDetail"`
		AsesmedKhusSuperTeeth        string `json:"superTeeth"`
		AsesmedKhusSuperTeethDetail  string `json:"superTeethDetail"`
		AsesmedKhusDiastema          string `json:"diastema"`
		AsesmedKhusDiastemaDetail    string `json:"diastemaDetail"`
		AsesmedKhusGigiAnomali       string `json:"gigiAnomali"`
		AsesmedKhusGigiAnomaliDetail string `json:"gigiAnomaliDetail"`
		AsesmedKhusOralLain          string `json:"lainnya"`
	}

	DcpptOdontogram struct {
		InsertDttm        time.Time
		Noreg             string
		AsesmedJenpel     string
		AsesmedKeluhUtama string
		InsertUserID      string
		KdBagian          string

		// RIWAYAT
		AsesmedRwytSkrg         string
		AsesmedRwytDulu         string
		AsesmedRwytObat         string
		AsesmedRwytPenyKlrg     string
		AsesmedRwytAlergi       string
		AsesmedRwytAlergiDetail string

		// Pemeriksaan Gigi
		AsesmedKhusPemGigi1       string
		AsesmedKhusPemGigi2       string
		AsesmedKhusPemGigi3       string
		AsesmedKhusPemGigi4       string
		AsesmedKhusPemGigi5       string
		AsesmedKhusPemGigi5Detail string

		// Data medik yang perlu diperhatikan
		AsesmedGolDarah          string
		AsesmedTd                string
		AsesmedTdDetail          string
		AsesmedPenyJantung       string
		AsesmedPenyJantungDetail string
		AsesmedDiabet            string
		AsesmedDiabetDetail      string
		AsesmedHaemop            string
		AsesmedHaemopDetail      string
		AsesmedHepat             string
		AsesmedHepatDetail       string
		AsesmedPenyLain          string
		AsesmedPenyLainDetail    string
		AsesmedAlergiObat        string
		AsesmedAlergiObatDetail  string
		AsesmedAlergiMknan       string
		AsesmedAlergiMknanDetail string
		AsesmedKebiasaanBuruk    string

		// Data Intra Oral
		AsesmedKhusOkAnterior        string
		AsesmedKhusOkPosterior       string
		AsesmedKhusOkMolar           string
		AsesmedKhusPalatum           string
		AsesmedKhusTorusP            string
		AsesmedKhusTorusM            string
		AsesmedKhusTorusMDetail      string
		AsesmedKhusSuperTeeth        string
		AsesmedKhusSuperTeethDetail  string
		AsesmedKhusDiastema          string
		AsesmedKhusDiastemaDetail    string
		AsesmedKhusGigiAnomali       string
		AsesmedKhusGigiAnomaliDetail string
		AsesmedKhusOralLain          string

		// ODONTOGRAM
		// AsesmedKhusOdontImages string
		AsesmedKhusOdont_11     string
		AsesmedKhusOdont_12     string
		AsesmedKhusOdont_13     string
		AsesmedKhusOdont_14     string
		AsesmedKhusOdont_15     string
		AsesmedKhusOdont_16     string
		AsesmedKhusOdont_17     string
		AsesmedKhusOdont_18     string
		AsesmedKhusOdont_21     string
		AsesmedKhusOdont_22     string
		AsesmedKhusOdont_23     string
		AsesmedKhusOdont_24     string
		AsesmedKhusOdont_25     string
		AsesmedKhusOdont_26     string
		AsesmedKhusOdont_27     string
		AsesmedKhusOdont_28     string
		AsesmedKhusOdont_31     string
		AsesmedKhusOdont_32     string
		AsesmedKhusOdont_33     string
		AsesmedKhusOdont_34     string
		AsesmedKhusOdont_35     string
		AsesmedKhusOdont_36     string
		AsesmedKhusOdont_37     string
		AsesmedKhusOdont_38     string
		AsesmedKhusOdont_41     string
		AsesmedKhusOdont_42     string
		AsesmedKhusOdont_43     string
		AsesmedKhusOdont_44     string
		AsesmedKhusOdont_45     string
		AsesmedKhusOdont_46     string
		AsesmedKhusOdont_47     string
		AsesmedKhusOdont_48     string
		AsesmedKhusOdont_51     string
		AsesmedKhusOdont_52     string
		AsesmedKhusOdont_53     string
		AsesmedKhusOdont_54     string
		AsesmedKhusOdont_55     string
		AsesmedKhusOdont_61     string
		AsesmedKhusOdont_62     string
		AsesmedKhusOdont_63     string
		AsesmedKhusOdont_64     string
		AsesmedKhusOdont_65     string
		AsesmedKhusOdont_81     string
		AsesmedKhusOdont_82     string
		AsesmedKhusOdont_83     string
		AsesmedKhusOdont_84     string
		AsesmedKhusOdont_85     string
		AsesmedKhusOdont_71     string
		AsesmedKhusOdont_72     string
		AsesmedKhusOdont_73     string
		AsesmedKhusOdont_74     string
		AsesmedKhusOdont_75     string
		AsesmedKhusGigiOdontPng string
	}

	DcpptSoap struct {
		KdBagian string `json:"kdBagian"`
		Noreg    string `json:"noreg"`
	}

	Anatomi struct {
		AnatomiId  int    `json:"id"`
		Dpjp       string `json:"dpjp"`
		Norm       string `json:"norm"`
		Nama       string `json:"nama"`
		Keterangan string `json:"keterangan"`
		UrlImage   string `json:"urlImage"`
	}

	AssementRawatJalanPerawat struct {
		InsertDttm                  time.Time
		KdBagian                    string `json:"kdBagian"`
		Noreg                       string `json:"noreg"`
		AseskepKel                  string `json:"asseskepKel"`
		AseskepRwytPnykt            string `json:"AssesKepRwytPenyakit"`
		AseskepRwytObat             string `json:"AssesKepRwytObat"`
		AseskepRwytObatDetail       string `json:"AssesKepRwytObatDetail"`
		AseskepTd                   string `json:"AssesKepTd"`
		AseskepNadi                 string `json:"AssesNadi"`
		AseskepSuhu                 string `json:"AssesSuhu"`
		AseskepRr                   string `json:"AssesRr"`
		AseskepBb                   string `json:"AssesBb"`
		AseskepTb                   string `json:"AssesTb"`
		AseskepAsesFungsional       string `json:"AssesAsesFungsional"`
		AseskepAsesFungsionalDetail string `json:"AssesAsesFungsionalDetail"`
		AseskepRj1                  string `json:"AseskepRJ1"`
		AseskepRj2                  string `json:"AseskepRJ2"`
		AseskepHslKajiRj            string `json:"AseskepHslKajiRj"`
		AseskepHslKajiRjTind        string `json:"AseskepHslKajiRjTind"`
		AseskepAsesNyeri            string `json:"AseskepAsesNyeri"`
		AseskepPsiko                string `json:"AseskepPsiko"`
		AseskepPsikoDetail          string `json:"AseskepPsikoDetail"`
		AseskepPulang1              string `json:"AseskepPulang1"`
		AseskepPulang1Detail        string `json:"AseskepPulang1Detail"`
		AseskepPulang2              string `json:"AseskepPulang2"`
		AseskepPulang2Detail        string `json:"AseskepPulang2Detail"`
		AseskepPulang3              string `json:"AseskepPulang3"`
		AseskepPulang3Detail        string `json:"AseskepPulang3Detail"`
		AseskepMslhKprwtan          string `json:"AseskepMslhKprwtan"`
		AseskepRencKprwtan          string `json:"AseskepRencKprwtan"`
	}

	Anamnesa struct {
		Keluhan          string `json:"keluhUtama"`
		Jenpel           string `json:"jenisPelayanan"`
		RiwayatSekarang  string `json:"rwtSekarang"`
		RiwayatDulu      string `json:"rwtDulu"`
		RiwayatObat      string `json:"rwtObat"`
		PenyakitKeluarga string `json:"rwtPenyKeluarga"`
		Alergi           string `json:"rwtPenyAlergi"`
		AlergiDetail     string `json:"rwtPenyAlergiDetail"`
		Gigi1            string `json:"khusPemGigi1"`
		Gigi2            string `json:"khusPemGigi2"`
		Gigi3            string `json:"khusPemGigi3"`
		Gigi4            string `json:"khusPemGigi4"`
		Gigi5            string `json:"khusPemGigi5"`
		GigiDetail       string `json:"khusPemGigi5Detail"`
	}

	DcpptSoapPasien struct {
		InsertDttm                   time.Time `json:"insertDttm"`
		InsertUserId                 string    `json:"insertUserID"`
		InsertPc                     string    `json:"insertPC"`
		JamCheckOut                  string    `json:"jamCheckOut"`
		KdBagian                     string    `json:"kdBagian"`
		Noreg                        string    `json:"noreg"`
		KdDpjp                       string    `json:"kdDpjp"`
		Subjectif                    string    `json:"subjectif"`
		Objectif                     string    `json:"objectif"`
		Asesmen                      string    `json:"asesmen"`
		Plan                         string    `json:"plan"`
		PpaPascaBedah                string    `json:"ppaPascaBedah"`
		IcdKerja                     string    `json:"ICDKerja"`
		IcdDeferensia                string    `json:"icdDeferensia"`
		Icd_9                        string    `json:"icd9"`
		Note                         string    `json:"note"`
		SkriningK1                   string    `json:"k1"`
		SkriningK2                   string    `json:"k2"`
		SkriningK3                   string    `json:"k3"`
		SkriningK4                   string    `json:"k4"`
		SkriningK5                   string    `json:"k5"`
		SkriningK6                   string    `json:"k6"`
		SkriningF1                   string    `json:"F1"`
		SkriningF2                   string    `json:"F2"`
		SkriningF3                   string    `json:"F3"`
		SkriningF4                   string    `json:"F4"`
		SkriningB1                   string    `json:"B1"`
		SkriningB2                   string    `json:"B2"`
		SkriningRj                   string    `json:"RJ"`
		SkriningR1                   string    `json:"R1"`
		SkriningR2                   string    `json:"R2"`
		SkriningR3                   string    `json:"R3"`
		SkriningR4                   string    `json:"R4"`
		SkriningUser                 string    `json:"user"`
		SkriningTgl                  time.Time `json:"tglSkrining"`
		SkriningJam                  string    `json:"jamSkrining"`
		AseskepKel                   string    `json:"asseskepKel"`
		AseskepRwytPnykt             string    `json:"AssesKepRwytPenyakit"`
		AseskepRwytObat              string    `json:"AssesKepRwytObat"`
		AseskepRwytObatDetail        string    `json:"AssesKepRwytObatDetail"`
		AseskepTd                    string    `json:"AssesKepTd"`
		AseskepNadi                  string    `json:"AssesNadi"`
		AseskepSuhu                  string    `json:"AssesSuhu"`
		AseskepRr                    string    `json:"AssesRr"`
		AseskepBb                    string    `json:"AssesBb"`
		AseskepTb                    string    `json:"AssesTb"`
		AseskepAsesFungsional        string    `json:"AssesAsesFungsional"`
		AseskepAsesFungsionalDetail  string    `json:"AssesAsesFungsionalDetail"`
		AseskepRj1                   string    `json:"AseskepRJ1"`
		AseskepRj2                   string    `json:"AseskepRJ2"`
		AseskepHslKajiRj             string    `json:"AseskepHslKajiRj"`
		AseskepHslKajiRjTind         string    `json:"AseskepHslKajiRjTind"`
		AseskepAsesNyeri             string    `json:"AseskepAsesNyeri"`
		AseskepPsiko                 string    `json:"AseskepPsiko"`
		AseskepPsikoDetail           string    `json:"AseskepPsikoDetail"`
		AseskepPulang1               string    `json:"AseskepPulang1"`
		AseskepPulang1Detail         string    `json:"AseskepPulang1Detail"`
		AseskepPulang2               string    `json:"AseskepPulang2"`
		AseskepPulang2Detail         string    `json:"AseskepPulang2Detail"`
		AseskepPulang3               string    `json:"AseskepPulang3"`
		AseskepPulang3Detail         string    `json:"AseskepPulang3Detail"`
		AseskepMslhKprwtan           string    `json:"AseskepMslhKprwtan"`
		AseskepRencKprwtan           string    `json:"AseskepRencKprwtan"`
		AseskepUser                  string    `json:"AseskepUser"`
		AseskepTgl                   time.Time `json:"AsesKepTgl"`
		AseskepJam                   string    `json:"AseskepJam"`
		AsesmedJenpel                string    `json:"AsesmedJenpel"`
		AsesmedKeluhUtama            string    `json:"AsesmedKeluhUtama"`
		AsesmedRwytSkrg              string    `json:"AsesmedRwtSkrg"`
		AsesmedRwytDulu              string    `json:"AsesmedRwtDulu"`
		AsesmedRwytObat              string    `json:"AsesmedRwtObat"`
		AsesmedRwytPenyKlrg          string    `json:"AsesmedRwtPenyKlrg"`
		AsesmedRwytAlergi            string    `json:"AsesmedRwtAlergi"`
		AsesmedRwytAlergiDetail      string    `json:"AsesmedRwtAlergiDetail"`
		AsesmedKhusPemGigi1          string    `json:"AsesmedKhusPemGigi1"`
		AsesmedKhusPemGigi2          string    `json:"AsesmedKhusPemGigi2"`
		AsesmedKhusPemGigi3          string    `json:"AsesmedKhusPemGigi3"`
		AsesmedKhusPemGigi4          string    `json:"AsesmedKhusPemGigi4"`
		AsesmedKhusPemGigi5          string    `json:"AsesmedKhusPemGigi5"`
		AsesmedKhusPemGigi5Detail    string    `json:"AsesmedKhusPemGigi5Detail"`
		AsesmedGolDarah              string    `json:"AsesmedGolDarah"`
		AsesmedTdDetail              string    `json:"AsesmedTdDetail"`
		AsesmedPenyJantung           string    `json:"AsesmedPenyJantung"`
		AsesmedPenyJantungDetail     string    `json:"AsesmedPenyJantungDetail"`
		AsesmedDiabet                string    `json:"AsesmedDiabet"`
		AsesmedDiabetDetail          string    `json:"AsesmedDiabetDetail"`
		AsesmedHaemop                string    `json:"AsesmedHaemop"`
		AsesmedHaemopDetail          string    `json:"AsesmedHaemopDetail"`
		AsesmedHepat                 string    `json:"AsesmedHepat"`
		AsesmedHepatDetail           string    `json:"AsesmedHepatDetail"`
		AsesmedPenyLain              string    `json:"AsesmedPenyLain"`
		AsesmedPenyLainDetail        string    `json:"AsesmedPenyLainDetail"`
		AsesmedAlergiObat            string    `json:"AsesmedAlergiObat"`
		AsesmedAlergiObatDetail      string    `json:"AsesmedAlergiObatDetail"`
		AsesmedAlergiMknan           string    `json:"AsesmedAlergiMknan"`
		AsesmedAlergiMknanDetail     string    `json:"AsesmedAlergiMknanDetail"`
		AsesmedKebiasaanBuruk        string    `json:"AsesmedKebiasaanBuruk"`
		AsesmedKhusOkAnterior        string    `json:"AsesmedKhusOkAnterior"`
		AsesmedKhusOkPosterior       string    `json:"AsesmedKhusOkPosterior"`
		AsesmedKhusOkMolar           string    `json:"AsesmedKhusOkMolar"`
		AsesmedKhusPalatum           string    `json:"AsesmedKhusPalatum"`
		AsesmedKhusTorusP            string    `json:"AsesmedKhusTorusP"`
		AsesmedKhusTorusM            string    `json:"AsesmedKhusTorusM"`
		AsesmedKhusTorusMDetail      string    `json:"AsesmedKhusTorusMDetail"`
		AsesmedKhusSuperTeeth        string    `json:"AsesmedKhusSuperTeeth"`
		AsesmedKhusSuperTeethDetail  string    `json:"AsesmedKhusSuperTeethDetail"`
		AsesmedKhusDiastema          string    `json:"AsesmedKhusDiastema"`
		AsesmedKhusDiastemaDetail    string    `json:"AsesmedKhusDiastemaDetail"`
		AsesmedKhusGigiAnomali       string    `json:"AsesmedKhusGigiAnomali"`
		AsesmedKhusGigiAnomaliDetail string    `json:"AsesmedKhusGigiAnomaliDetail"`
		AsesmedKhusOralLain          string    `json:"AsesmedKhusOralLain"`
	}
)

func (Anatomi) TableName() string {
	return "vicore_soap.anatomi"
}

func (DcpptSoapPasien) TableName() string {
	return "vicore_rme.dcppt_soap_pasien"
}

func (AssementRawatJalanPerawat) TableName() string {
	return "vicore_rme.dcppt_soap_pasien"
}

func (DcpptSoap) TableName() string {
	return "vicore_rme.dcppt_soap_pasien"
}

func (Odontograms) TableName() string {
	return "vicore_rme.odontogram"
}

func (DcpptOdontogram) TableName() string {
	return "vicore_rme.dcppt_soap_pasien"
}

func (KebEdukasi) TableName() string {
	return "vicore_rme.dcppt_soap_pasien"
}
