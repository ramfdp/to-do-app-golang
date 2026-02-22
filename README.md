# Aplikasi To-Do List Golang

Aplikasi ini adalah program _Command Line Interface_ (CLI) sederhana berbasis bahasa pemrograman Go (Golang) untuk mengelola daftar tugas (To-Do List).

## Deskripsi `main.go`

File `main.go` berisi seluruh kode dasar dan logika utama dari aplikasi ini. Program ini berjalan langsung di terminal/konsol dan terus berinteraksi dengan pengguna sampai pengguna memilih untuk keluar.

### Fitur Utama

Aplikasi menyediakan menu dengan 3 pilihan fitur:

1. **Tambah Tugas:** Pengguna dapat memasukkan nama tugas baru. Secara otomatis, tugas yang ditambahkan akan memiliki status awal "Belum Selesai".
2. **Lihat Tugas:** Menampilkan daftar dari seluruh tugas. Daftar tugas dicetak satu per satu bersama dengan nomor urutan masuk dan status pelaksanaannya.
3. **Keluar:** Menghentikan eksekusi perulangan utama dan menutup program.

### Struktur Data Inti

Program menggunakan tipe data buatan (Struct) yang bernama `task` untuk mengelompokkan informasi setiap tugas menjadi satu kesatuan:

- `name` (string): Digunakan untuk menyimpan nama dari tugas terkait.
- `completed` (bool): Digunakan untuk menyatakan status tugas, di mana nilai `false` berarti "Belum Selesai" dan nilai `true` berarti "Selesai".

Selain itu, karena jumlah tugas bisa terus bertambah dari waktu ke waktu, seluruh data masing-masing `task` disimpan secara kolektif di dalam sebuah wadah dinamis atau array fleksibel (_slice_) dengan nama `tasks`.

### Komponen Teknis

Berikut adalah detail-detail komponen Go yang digunakan di dalam skrip `main.go`:

- **`bufio.Scanner`:** Digunakan untuk membaca input pengguna dari keyboard. Berbeda dengan `fmt.Scan()`, `bufio.Scanner` bisa menangkap satu baris penuh kalimat termasuk karakter spasi yang ada di dalamnya.
- **`for {}` (Infinite Loop):** Digunakan pada fungsi `main()` untuk terus memutar menu berulang kali setiap operasi selesai hingga pengguna memilih opsi untuk menghentikan loop itu.
- **`switch`:** Logika kontrol alur yang digunakan untuk membaca nilai string input menu yang dipilih lalu menjalankan perintah spesifik yang sesuai.
- **`append()`:** Digunakan setiap kali ada tugas baru untuk menyisipkannya persis di bagian akhir (elemen ujung) dari array fleksibel (_slice_) `tasks`.
- **`for _, _ := range tasks` (Range Loop):** Mekanisme perulangan tingkat lanjut yang digunakan dalam Go untuk menjelajahi elemen-elemen secara berurutan di suatu _slice_ atau _array_ yang kemudian diperlukan saat kita mau mencetak daftar seluruh daftarnya.

## Cara Menjalankan Aplikasi

1. Buka terminal atau Command Prompt di komputer Anda.
2. Arahkan masuk ke dalam folder tempat file `main.go` berada.
3. Jalankan perintah Go berikut di layar terminal:
   ```bash
   go run main.go
   ```
