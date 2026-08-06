package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func tampilkanJSON(tasks []Task) {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		fmt.Println("Gagal membuat JSON")
		return
	}

	fmt.Println(string(data))
}

func simpanTasks(tasks []Task) {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		fmt.Println("Gagal membuat JSON")
		return
	}

	err = os.WriteFile("tasks.json", data, 0644)
	if err != nil {
		fmt.Println("Gagal menyimpan file")
		return
	}

	fmt.Println("Data berhasil disimpan ke tasks.json")
}

func muatTasks() []Task {
	data, err := os.ReadFile("tasks.json")
	if os.IsNotExist(err) {
		return []Task{}
	}
	
	if err != nil {
		fmt.Println("Gagal membuka tasks.json")
		return []Task{}
	}

	var tasks []Task

	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Println("Gagal membaca data")
		return []Task{}
	}

	return tasks
}