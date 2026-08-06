package main

type Task struct {
	Nama   string
	Status string
}

func cariIndexTask(tasks []Task, namaCari string) (int, bool) {
	for index, tugas := range tasks {
		if tugas.Nama == namaCari {
			return index, true
		}
	}

	return -1, false
}