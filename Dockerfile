# Menggunakan image Docker resmi Golang sebagai base image
FROM golang:1.16-alpine

# Menyalin kode proyek ke dalam container
WORKDIR /go/src/app
COPY . .

# Mengambil dependensi menggunakan go mod
RUN go mod download

# Membangun binary dari proyek Go
RUN go build -o handler .

# Menjalankan fungsi saat container dijalankan
CMD ["./handler"]
