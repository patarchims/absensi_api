## AMBIL ANTREAN UNTUK UMUM
## AMBIL ANTREAN UNTUK UMUM



// NOMOR KARTU DARI MANA ?
// NORM HANYA ADA UNTUK PASIEN
// JENISKUNJUNGAN APA ?
// NOMOR REFERENSI ITU APA ?


// DAPATKAN NOMOR KARTU DARI BPJS
// DAPATKAN NIK DARI STATE
// NO HP DARI STATE
// KODE POLI DARI JSON API
// KALAU PASIEN SUDAH ADAH NORM NYA,
// KALAU KARYAWAN BELUM TENTTU ADA
// TANGGAL PERIKSA DI DAPAT DARI SELECT DATE
// KODE DOKTER DARI JSON OBJECT
// JENIS KUNJUNGAN ITU APA ?
// NO RUJUKAN DI DAPAT DARI SELECT RUJUKAN
//


// INSERT KE REKAM.DREGISTER
// INSERT KE ANTRIAN POLI TUJUAN
// INSERT KE REKAM.ANTRIAN.OL 
// GENERATE NOMOR ANTRIAN, NOMOR BOOKING,


<!-- jenis pasien -->

MRC 
NMRC


mrn => nomor rekam medik
cdttm => time booking,
jenis => online
jenis => Racikan & Non racikan => nrc
tanggal => tanggal insert hari H
jam => jam saat ini
time_elapsed => berapa lama dilayani , yang statusnya false,
1 nomor 10 menit, => /tanggal hari ini.
nomor antrean => generate nomor antrean berdasarkan tanggal,.
kode_booking => ,
GENERATE KODE BOKING LAGI DI kode_booking.


sudo docker exec -i 2ce778d47632 sh -c 'exec mysql -u root -pperrumahsakit' < /all_db.sql



scp -P 136 .\all_db.sql root@103.165.236.12:/