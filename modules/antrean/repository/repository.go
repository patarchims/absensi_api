package repository

import (
	"absensi_api/modules/antrean"
	"absensi_api/modules/antrean/entity"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type antreanRepository struct {
	DB *gorm.DB
}

func NewLibRepository(db *gorm.DB) entity.AntreanRepository {
	return &antreanRepository{
		DB: db,
	}
}

func (lu *antreanRepository) GetAntreanResep(ctx context.Context) (res []antrean.AntreanResep, err error) {
	var results []antrean.AntreanResep

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}

func (lu *antreanRepository) GetAntreanPasien(ctx context.Context, kodeDokter string) (res []antrean.AntrianPasien, err error) {
	query := "SELECT b.no_antrian AS no_antrean,  b.debitur AS debitur, b.kode_debitur AS kode_debitur,  a.noreg AS noreg, b.reg_type, b.id AS mrn, b.`status`, b.keterangan, e.jeniskelamin AS jenis_kelamin,  e.tgllahir AS tgllahir, b.proses, b.nama AS nama_pasien, c.bagian, c.pelayanan, d.nama AS nama_dokter FROM vicore_tmp.antrian_pasien AS a INNER JOIN vicore_tmp.antrian_ol AS b ON b.noreg=a.noreg LEFT JOIN vicore_lib.kpelayanan AS c ON c.kd_bag=a.kd_tujuan LEFT JOIN vicore_hrd.kemployee AS d ON d.idk=a.kd_dokter INNER JOIN vicore_his.dprofilpasien AS e ON e.id=b.id WHERE a.kd_dokter=?"
	result := lu.DB.WithContext(ctx).Raw(query, kodeDokter).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (lu *antreanRepository) GetDetailPasien(ctx context.Context, noRm string) (res antrean.DprofilePasien, err error) {
	query := `SELECT hp, id,nik,nokapst,nama,tempatlahir, COALESCE(LPAD(DAY(tgllahir), 2, '0'),'01') HAR,COALESCE(MONTHNAME(tgllahir),'January') AS BUL,
	COALESCE(YEAR(tgllahir),'2000') AS TAH, jeniskelamin,status,negara,propinsi,kabupaten,kecamatan,kelurahan,rtrw,alamat,alamat2,
	COALESCE(hp,telp) AS CPN, agama,suku,pendidikan,pekerjaan,cp_name,cp_number,cp_relasi, TIMESTAMPDIFF(YEAR,tgllahir, CURDATE()) 
	AS tahun,(TIMESTAMPDIFF(MONTH,tgllahir, CURDATE())%12) AS bulan,((DATEDIFF(CURDATE(),tgllahir) % 365)%30) AS hari
	FROM vicore_his.dprofilpasien WHERE id=? LIMIT 1 `

	result := lu.DB.WithContext(ctx).Raw(query, noRm).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (lu *antreanRepository) GetRiwayatPasien(ctx context.Context, noRM string) (res []antrean.RiwayatPasien, err error) {
	query := `SELECT DISTINCT(vicore_usr.users.email) AS email, dregister.noreg,
	dregister.reg_insert_dttm, vicore_lib.kpelayanan.bagian,
	COALESCE(vicore_hrd.kemployee.nama,'None') AS dokter,
	dregister.umur, vicore_lib.kdebitur.debitur, COALESCE(vicore_jkn.dsep.no_sep,'-') AS no_sep 
	FROM vicore_his.dregister LEFT JOIN vicore_jkn.dsep ON dregister.noreg=vicore_jkn.dsep.noreg 
	LEFT JOIN vicore_lib.kpelayanan ON dregister.kd_tujuan=vicore_lib.kpelayanan.kd_bag 
	LEFT JOIN vicore_hrd.kemployee ON dregister.kd_dokter=vicore_hrd.kemployee.idk 
	LEFT JOIN vicore_lib.kdebitur ON dregister.kd_debitur=vicore_lib.kdebitur.kode 
	LEFT JOIN vicore_usr.users ON dregister.reg_user_id=vicore_usr.users.user_id 
	WHERE dregister.id=?  ORDER BY dregister.noreg DESC`

	result := lu.DB.WithContext(ctx).Raw(query, noRM).Scan(&res)
	if result.Error != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return res, errors.New(message)
	}

	return res, nil
}

func (lu *antreanRepository) GetBookKamar(ctx context.Context) (res []antrean.BookKamar, err error) {
	var results []antrean.BookKamar

	errs := lu.DB.Find(&results).Error

	if errs != nil {
		message := fmt.Sprintf("Error %s, Data tidak ditemukan", err.Error())
		return results, errors.New(message)
	}

	return results, nil
}
