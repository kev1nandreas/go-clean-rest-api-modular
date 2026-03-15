# Modular Structure

Repository ini dibagi per fitur agar setiap module bisa berkembang dengan dependency yang tetap terarah.

## Top-level layout

- `modules/auth`: module autentikasi
- `modules/book-system`: module pengelolaan buku
- `shared`: package reusable lintas module
- `env`: helper pembacaan environment variable
- `cmd`: executable tambahan seperti seeder
- `docs`: artefak Swagger yang digenerate

## Aturan dependency

Dependency mengalir dari luar ke dalam:

1. `presentation` menerima request HTTP dan menerjemahkan input/output.
2. `app` menjalankan use case, orchestration, query, command, dan event dispatch.
3. `domain` menyimpan entity, value object, event, dan repository contract.
4. `infrastructures` mengimplementasikan kontrak domain atau adapter eksternal.

`domain` tidak boleh bergantung pada `app`, `presentation`, atau `infrastructures`.

## Struktur module standar

Setiap module mengikuti bentuk dasar berikut:

- `internal/domain`: model inti dan kontrak bisnis
- `internal/app`: use case dan orchestration layer
- `internal/infrastructures`: adapter database, cache, broker, atau sink eksternal
- `internal/presentation`: route, middleware, dan controller HTTP

## Detail alur `modules/book-system/internal`

### `app/commands`

Folder ini berisi handler untuk operasi yang mengubah state, misalnya create, update, dan delete book.

Tanggung jawab:

- mengambil entity dari repository bila dibutuhkan
- memodifikasi entity melalui method domain
- menyimpan perubahan ke repository
- membentuk domain event setelah mutasi berhasil

Contoh alur:

- `UpdateBookHandler` mengambil buku dari repository
- entity `Book` menjalankan `ApplyUpdate`
- repository Postgres menyimpan hasil update
- handler mengembalikan `BookUpdatedEvent` ke service

### `app/errors`

Berisi error bisnis yang bisa dipahami lintas layer.

Tanggung jawab:

- menyediakan sentinel error seperti `book not found`
- menyederhanakan mapping error repository ke response HTTP

Controller memakai package ini untuk membedakan error `404` dan `500` tanpa bergantung ke error database mentah.

### `app/listeners`

Berisi listener untuk domain event setelah command selesai.

Tanggung jawab:

- invalidasi cache list buku
- audit/logging aktivitas perubahan data
- menggabungkan banyak listener lewat dispatcher tunggal

Di `book-system`, dispatcher memanggil listener Redis untuk invalidasi cache dan listener Mongo-style audit log untuk mencatat event.

### `app/providers`

Composition root untuk module.

Tanggung jawab:

- membuat repository Postgres
- membuat cache adapter Redis
- membuat audit logger
- merakit query handler, command handler, listener, service, lalu controller

Folder ini dipakai oleh `modules/book-system/module.go` agar wiring dependency tidak tercecer di banyak file.

### `app/queries`

Berisi read use case yang fokus ke operasi baca.

Tanggung jawab:

- menjalankan query list/detail book
- memanfaatkan cache read-model jika tersedia
- menjaga logic baca terpisah dari logic mutasi

Di module ini, query list buku membaca Redis terlebih dahulu sebelum fallback ke repository Postgres.

### `app/services`

Facade use case yang dipanggil controller.

Tanggung jawab:

- menjadi pintu masuk stabil untuk layer HTTP
- mendelegasikan operasi baca ke `queries`
- mendelegasikan operasi tulis ke `commands`
- menjalankan event dispatch setelah command berhasil

Dengan pola ini, controller tidak perlu tahu detail command, query, listener, atau cache invalidation.

### `domain/entities`

Berisi entity inti module.

Pada `book-system`, entity `Book` memegang field persistence sekaligus behavior sederhana seperti:

- `NewBook` untuk normalisasi data saat create
- `ApplyUpdate` untuk partial update tanpa mengosongkan field yang tidak dikirim

### `domain/events`

Berisi representasi kejadian bisnis yang muncul setelah mutasi state.

Contoh event:

- `book.created`
- `book.updated`
- `book.deleted`

Event ini dibentuk di command handler lalu dikonsumsi listener.

### `domain/repositories`

Berisi kontrak repository yang dipakai layer `app`.

Contract hanya menyatakan kemampuan yang dibutuhkan use case, misalnya:

- list dengan pagination dan sorting
- find by id
- create, update, delete entity

Implementasi detail tetap berada di folder infrastructure.

### `domain/valueobjects`

Berisi object kecil yang menyatukan aturan validasi atau normalisasi data lintas use case.

Pada module buku, `BookListParams` dipakai untuk:

- menyimpan page, page size, sort, order
- menormalisasi field sorting agar aman dipakai di query SQL
- membentuk cache key yang konsisten untuk Redis

### `infrastructures/postgres`

Adapter persistence utama untuk module buku.

Tanggung jawab:

- mengimplementasikan `BookRepository`
- menerjemahkan entity ke operasi GORM
- membungkus `record not found` menjadi error bisnis module

### `infrastructures/postgres/migration`

Berisi entrypoint migrasi khusus module.

Tanggung jawab:

- menentukan model apa saja yang dimigrasikan oleh module
- menjadi titik panggil yang jelas dari `bookmodule.AutoMigrate`

Memisahkan migrasi per module memudahkan saat jumlah entity bertambah.

### `infrastructures/postgres/seeders`

Berisi seeder data contoh khusus module.

Tanggung jawab:

- membuat data sample `Book`
- dipanggil dari `cmd/seeder`
- menjaga logic seed terpisah dari bootstrap module utama

### `infrastructures/redis`

Adapter cache untuk read-model buku.

Tanggung jawab:

- menyimpan hasil list buku berdasarkan pagination dan sorting
- membaca ulang hasil cache saat query berulang
- menghapus cache list saat ada perubahan data

Folder ini dipakai oleh `app/queries` dan `app/listeners`.

### `infrastructures/mongo`

Tempat adapter audit/event sink yang diarahkan ke penyimpanan dokumen.

Di template ini implementasinya masih berupa contoh audit logger berformat dokumen Mongo-style yang dicatat ke log aplikasi. Tujuannya memberi jalur integrasi nyata untuk event tanpa memaksa koneksi Mongo aktif sejak awal.

Ketika project sudah siap memakai Mongo sungguhan, adapter ini bisa diganti tanpa mengubah controller, service, command, atau query.

### `presentation/controllers`

Controller HTTP bertugas untuk:

- bind dan validasi request JSON/query
- memanggil `app/services`
- menerjemahkan hasil menjadi response JSON standar
- memetakan error bisnis menjadi status code yang tepat

### `presentation/middlewares`

Berisi middleware khusus module buku, bukan middleware global.

Pada module ini middleware dipakai untuk:

- menandai request source per route buku
- menambahkan header konteks module pada response

Middleware lokal module cocok untuk kebutuhan yang hanya relevan pada satu bounded context.

### `presentation/routes`

Tempat registrasi route HTTP untuk module buku.

Tanggung jawab:

- membuat sub-group `/books`
- memasang middleware module
- memasang middleware shared seperti API key dan JWT
- menghubungkan endpoint ke controller

## Alur request lengkap pada `book-system`

### Read flow `GET /books`

1. Route `/books` masuk melalui `presentation/routes`.
2. Middleware module mengisi request source dan header konteks.
3. Controller membaca query pagination/sort.
4. Controller membentuk `domain/valueobjects.BookListParams`.
5. Service meneruskan ke query handler.
6. Query handler mencoba baca cache Redis.
7. Jika cache miss, query handler memanggil repository Postgres.
8. Hasil query disimpan kembali ke cache.
9. Controller mengembalikan response paginated.

### Write flow `POST/PUT/DELETE /books`

1. Route buku melewati middleware module dan middleware shared security.
2. Controller bind request body lalu memanggil service.
3. Service memanggil command handler yang sesuai.
4. Command handler memuat dan/atau memodifikasi entity `Book`.
5. Repository Postgres menyimpan perubahan.
6. Command handler menghasilkan domain event.
7. Service mengirim event ke dispatcher listener.
8. Listener Redis menghapus cache list buku.
9. Listener audit mencatat event untuk kebutuhan observability.
10. Controller mengirim response HTTP ke client.

## Shared packages yang dipakai lintas module

- `shared/pagination`: parsing query pagination umum
- `shared/response`: format response JSON konsisten
- `shared/cache`: kontrak cache Redis client
- `shared/database`: bootstrap koneksi PostgreSQL
- `shared/middleware`: API key dan JWT middleware global

## Entry point yang relevan

- `main.go`: bootstrap aplikasi HTTP, load env, koneksi DB/cache, registrasi module
- `cmd/seeder/main.go`: load env, migrasi, lalu panggil seeder per module

Dengan struktur ini, penambahan fitur baru di `book-system` sebaiknya mengikuti pola yang sama: tambah entity/value object bila perlu, buat query/command baru, wire di provider, lalu expose lewat controller dan route.
