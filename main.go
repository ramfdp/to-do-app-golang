package main

import (
	"bufio"
	"fmt"
	"os"
)

type task struct {
	name      string
	completed bool
}

var tasks []task

func main() {
	// Scanner untuk membaca input user (termasuk spasi)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n--- APLIKASI TO-DO LIST ---")
		fmt.Println("1. Tambah Tugas")
		fmt.Println("2. Lihat Tugas")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih menu (1-3): ")

		// Membaca input menu
		scanner.Scan()
		pilihan := scanner.Text()

		// 3. SWITCH: Logika percabangan
		switch pilihan {
		case "1":
			fmt.Print("Masukkan nama tugas: ")
			scanner.Scan()
			namaTugas := scanner.Text()
			tambahTugas(namaTugas)
		case "2":
			lihatTugas()
		case "3":
			fmt.Println("Sampai jumpa!")
			return // Keluar dari fungsi main (stop program)
		default:
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func tambahTugas(nama string) {
	// Membuat object Task baru
	newTask := task{
		name:      nama,
		completed: false,
	}
	// Append digunakan untuk memasukkan item ke dalam Slice
	tasks = append(tasks, newTask)
	fmt.Printf("Berhasil menambahkan: %s\n", nama)
}

func lihatTugas() {
	fmt.Println("\n--- Daftar Tugas ---")
	// 5. RANGE LOOP: Cara iterasi slice di Go
	// i adalah index, task adalah value
	for i, task := range tasks {
		status := "Belum Selesai"
		if task.completed {
			status = "Selesai"
		}
		// %d untuk angka, %s untuk string
		fmt.Printf("%d. %s [%s]\n", i+1, task.name, status)
	}
}
