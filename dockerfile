# menggunakan official iamge golang versi terbaru sebagai base image

FROM golang:1.25-alpine

# set working directory di dalam container
WORKDIR /app

# copy file config dependancy (go.mod dan go.sum) ke dalam container
COPY go.mod go.sum ./

# download dependancy yang dibutuhkan
RUN go mod download

# copy semua file source code ke dalam container
COPY . .

# build aplikasi dengan output binary bernama "app"
RUN go build -o server ./cmd/server.go

# beritahu port yang digunakan
EXPOSE 7860

# jalankan aplikasi ketika container dijalankan
CMD ["./server"]