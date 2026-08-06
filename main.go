package main

import "fmt"

func tampilkanTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("Belum ada tugas")
	} else {
		for nomor, tugas := range tasks {
			fmt.Println(nomor+1, tugas.Nama, "Status", tugas.Status)
		}
	}
}

func ubahStatus(tasks []Task) []Task {
	var namaCari string
	var statusBaru string

	fmt.Print("Masukkan nama tugas: ")
	fmt.Scan(&namaCari)

	nomor, ditemukan := cariIndexTask(tasks, namaCari)

	if !ditemukan {
		fmt.Println("Tugas tidak ditemukan")
		return tasks
	}

	fmt.Print("Masukkan status baru: ")
	fmt.Scan(&statusBaru)

	if statusValid(statusBaru) {
		tasks[nomor].Status = statusBaru
		fmt.Println("Status berhasil diperbarui")
	} else {
		fmt.Println("Status tidak valid. Gunakan todo, in_progress, atau done")
	}
	
	return tasks
}

func tambahTugas(tasks []Task) []Task {
	var tugas string
		
	fmt.Print("Input tugas: ")
	fmt.Scan(&tugas)

	_, ditemukan := cariIndexTask(tasks, tugas)

	if ditemukan {
		fmt.Println("Tugas sudah ada")
		return tasks
	}

	tugasBaru := Task{
		Nama: tugas,
		Status: statusTodo,
	}

	tasks = append(tasks, tugasBaru)

	return tasks
}

func cariDanTampilkanTask(tasks []Task) {
	var namaCari string

	fmt.Print("Masukkan nama tugas: ")
	fmt.Scan(&namaCari)

	index, ditemukan := cariIndexTask(tasks, namaCari)

	if !ditemukan {
		fmt.Println("Tugas tidak ditemukan")
	} else {
		tugas := tasks[index]
		fmt.Println("Tugas:", tugas.Nama)
		fmt.Println("Status:", tugas.Status) 
	}
}

func hapusTugas(tasks []Task) []Task {
	var namaCari string

	fmt.Print("Masukkan nama tugas yang ingin dihapus: ")
	fmt.Scan(&namaCari)

	index, ditemukan := cariIndexTask(tasks, namaCari)

	if !ditemukan {
		fmt.Println("Tugas tidak ditemukan")
		return tasks
	}

	tasks = append(tasks[:index], tasks[index+1:]...)
	fmt.Println("Tugas berhasil dihapus")
	return tasks
}

func tampilkanRingkasan(tasks []Task) {
	jumlahTodo := 0
	jumlahInProgress := 0
	jumlahDone := 0

	for _, tugas := range tasks {
		switch tugas.Status {
		case statusTodo:
			jumlahTodo += 1
		case statusInProgress:
			jumlahInProgress += 1
		case statusDone:
			jumlahDone += 1
		}
	}

	fmt.Println("Todo:", jumlahTodo)
	fmt.Println("In progress:", jumlahInProgress)
	fmt.Println("Done:", jumlahDone)
}

func main() {
	var pilihan int

	tasks := muatTasks()

	for {
		fmt.Println("1. Tambah tugas")
		fmt.Println("2. Lihat daftar tugas")
		fmt.Println("3. Ubah status tugas")
		fmt.Println("4. Cari tugas")
		fmt.Println("5. Hapus tugas")
		fmt.Println("6. Lihat ringkasan status")
		fmt.Println("7. Lihat data JSON")
		fmt.Println("0. Keluar")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tasks = tambahTugas(tasks)
			simpanTasks(tasks)
		case 2:
			tampilkanTasks(tasks)
		case 3:
			tasks = ubahStatus(tasks)
			simpanTasks(tasks)
		case 4:
			cariDanTampilkanTask(tasks)
		case 5:
			tasks = hapusTugas(tasks)
			simpanTasks(tasks)
		case 6:
			tampilkanRingkasan(tasks)
		case 7:
			tampilkanJSON(tasks)
		case 0:
			fmt.Println("Program selesai")
			return
		default:
			fmt.Println("Pilihan tidak tersedia")
		}
	}
}