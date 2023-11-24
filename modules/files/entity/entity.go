package entity

/*
Dalam Clean Architecture, "usecase" dan "interactor" memiliki arti yang sama: ini adalah komponen yang berisi logika bisnis. Presenter dalam arsitektur ini tidak mengandung logika bisnis apa pun. Tugas presenter adalah memetakan struktur data yang dikembalikan oleh interaksi use case ke dalam struktur data yang paling nyaman untuk dilihat.
*/
type SoapUseCase interface {
}

/*
Dalam konteks Clean Architecture, sebuah repository adalah sebuah pola desain yang bertanggung jawab untuk berkomunikasi antara domain atau use case dengan sumber daya data yang ada, seperti database, sistem file, atau sumber daya eksternal lainnya. Dalam struktur Clean Architecture, repository berada di antara domain atau use case dengan implementasi konkrit dari sumber daya data.

Tujuan utama dari penggunaan repository dalam Clean Architecture adalah untuk memisahkan logika bisnis dari logika akses data. Dengan demikian, struktur aplikasi dapat tetap bersih dan terorganisir, memungkinkan penggantian atau pembaruan sumber daya data tanpa memengaruhi logika bisnis di dalamnya.

Repository biasanya berisi operasi-operasi dasar seperti menyimpan data, mengambil data, menghapus data, dan memperbarui data. Dengan menggunakan pola desain ini, kode aplikasi menjadi lebih modular dan dapat diuji dengan lebih baik karena logika bisnis tidak terikat langsung dengan sumber daya data yang spesifik.

Dengan demikian, repository merupakan komponen penting dalam Clean Architecture karena membantu dalam mencapai prinsip-prinsip penting seperti pemisahan kepentingan dan ketergantungan, pengujian yang lebih mudah, dan kemampuan untuk mengganti sumber daya data tanpa mempengaruhi logika bisnis secara langsung.
*/
type SoapRepository interface {

	// =============VERSION 2
}

/*
Dalam konteks Clean Architecture, mapper biasanya merujuk pada sebuah komponen yang bertanggung jawab untuk mengonversi data dari satu bentuk ke bentuk lainnya. Mapper ini digunakan untuk memetakan data antara berbagai layer dalam aplikasi, seperti antara layer domain dan layer data, atau antara objek domain dengan representasi data yang disimpan di database.

Salah satu tujuan utama dari penggunaan mapper dalam Clean Architecture adalah untuk memisahkan struktur data yang digunakan di dalam domain dengan struktur data yang digunakan di luar domain, misalnya dalam database atau antarmuka pengguna. Dengan adanya mapper, kita dapat dengan mudah mengubah format atau struktur data tanpa perlu memodifikasi langsung objek domain atau struktur bisnis utama, memastikan bahwa perubahan pada representasi data tidak memengaruhi logika bisnis.

Mapper dalam Clean Architecture juga membantu dalam memastikan bahwa perubahan pada entitas atau objek domain tidak secara langsung mempengaruhi representasi data yang tersimpan di sumber daya data eksternal. Ini memungkinkan fleksibilitas dalam pengembangan aplikasi, memungkinkan perubahan pada struktur data tanpa memengaruhi operasi bisnis yang mendasarinya.

Secara keseluruhan, mapper dalam Clean Architecture membantu dalam menjaga pemisahan antara berbagai layer dalam aplikasi, memungkinkan fleksibilitas, dan mempermudah pemeliharaan dan pengembangan kode yang lebih terorganisir.
*/
type SoapMapper interface {
}
