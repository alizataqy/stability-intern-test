## Setup

Install dependencies:
go mod tidy

Run the server:
go run main.go

Server will run at:
http://localhost:3000

## API Endpoints

| Method   | Endpoint        | Description         |
|----------|-----------------|---------------------|
| `GET`    | `/tasks`        | Get all tasks       |
| `GET`    | `/tasks/:id`    | Get a task by ID    |
| `POST`   | `/tasks`        | Create a new task   |
| `PUT`    | `/tasks/:id`    | Update a task by ID |
| `DELETE` | `/tasks/:id`    | Delete a task by ID |

---


## Issues i found
1. **Bug in creating data** 
ketika melakukan create "id" nya itu 0 pas return kan harusnya increment 

2. **Tidak ada validation**
ketika mengisi title itu bisa null / cuma isi spasi saja 

3. **bug ketika delete**
ketika masukan id yang tidak ada harusnya status codenya itu 404 tapi yang muncul itu 200 

4. **ID not found (GET :id)**
ketika masukan id yang tidak ada harusnya status codenya itu 404 tapi yang muncul itu 200 

5. **Create status code**
harusnya pas create itu status codenya 201

6. **create payloadnya random tetap bisa**
harusnya ketika payloadnya tidak ada itu tidak bisa create / error

## How i fixed them

1. **Bug in creating data:** Diperbaiki di `store/task_store.go`. Saat melakukan *insert* data baru, ID diatur otomatis secara *increment* menggunakan variabel internal penghitung. ID dari task baru akan me-return angka yang sudah bertambah.
2. **Tidak ada validation:** Ditambahkan validasi pada `CreateTask` dan `UpdateTask` di *handler*. Validasi memanfaatkan `strings.TrimSpace()` agar *title* yang berisi spasi saja akan tetap tertolak dan mengembalikan HTTP `400 Bad Request`.
3. **Bug ketika delete:** Memperbaiki pengkondisian (if) pada `DeleteTask` agar memberikan respons HTTP `404 Not Found` ketika proses delete gagal / ID tidak ditemukan.
4. **ID not found (GET :id):** Menambahkan pengecekan *null*/*nil* pada hasil pencarian dari *store*. Apabila *task* mengembalikan `nil`, API seketika merespon dengan status `404 Not Found`.
5. **Create status code:** Mengganti HTTP code dari `200 (OK)` menjadi standar API untuk proses penciptaan yaitu `201 (Created)` di fungsi `CreateTask`.
6. **Create payloadnya random tetap bisa:** Membuat struktur DTO (*Data Transfer Object*) bernama `models.TaskInput` yang dipakai untuk me-*parse* payload JSON (`c.BodyParser`). Struktur ini hanya menerima `title` dan `done`, menghindari injeksi data tak terduga (*mass assignment*) ke *model* utama `Task`.


## Improvement i made

1. **Penambahan Struct Input:** 
Menggunakan `models.TaskInput` membatasi modifikasi eksternal hanya pada kolom-kolom yang memang diizinkan dari sisi aplikasi.
2. **Konsistensi HTTP Status Code:** Endpoint dipastikan sudah mengikuti referensi arsitektur REST yang baik, menggunakan `200` jika berhasil, `201` untuk manipulasi data sukses (create), `400` buat validasi error client, dan `404` untuk item yang menghilang atau tidak ketemu.
3. **Validasi Data:** Tidak hanya mengandalkan pengecekan *string* kosong (`""`), tetapi memanfaatkan validasi terhadap *whitespace* (`strings.TrimSpace(...)`), yang bisa sangat berpotensi lolos dan masuk ke API oleh *user*.
4. **Respons JSON Berformat Standar:** Menyelaraskan seluruh *return body* ke format yang berisi `status`, `message`, dan `data` supaya mudah dikonsumsi.
5. **Penambahan Method PUT/UPDATE:** Menulis handler baru yaitu `UpdateTask` di `task_handler.go` dan menambahkan endpointnya (misal `PUT /tasks/:id`) untuk menangani fungsi perubahan/update data referensi ID tertentu.