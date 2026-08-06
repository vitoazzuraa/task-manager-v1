package main

const statusTodo = "todo"
const statusInProgress = "in_progress"
const statusDone = "done"

func statusValid(statusBaru string) bool {
	switch statusBaru {
	case statusTodo, statusInProgress, statusDone:
		return true
	default:
		return false
	}
}