package main

import "testing"

func TestStatusValid(t *testing.T) {
	if !statusValid(statusTodo) {
		t.Error("status todo seharusnya valid")
	}

	if !statusValid(statusInProgress) {
		t.Error("status in_progress seharusnya valid")
	}

	if statusValid("selesai") {
		t.Error("status selesai seharusnya tidak valid")
	}
}