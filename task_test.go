package main

import "testing"

func TestCariIndexTask(t *testing.T) {
	tasks := []Task{
		{Nama: "Makan", Status: statusTodo},
		{Nama: "Belajar", Status: statusDone},
	}

	 index, ditemukan := cariIndexTask(tasks, "Belajar")

	if !ditemukan {
		t.Error("Belajar seharusnya ditemukan")
	}

	if index != 1 {
		t.Error("index seharusnya 1")
	}

	_, ditemukan = cariIndexTask(tasks, "Tidur")

	if ditemukan {
		t.Error("tugas Tidur seharusnya tidak ditemukan")
	}
}

