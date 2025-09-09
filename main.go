// main.go
package main

func main() {
	addItem("101", "Alice")
	addItem("102", "Bob")

	getAll()

	getById("101")

	updateItem("102", "Bobby")
	getById("102")

	deleteItem("101")
	getAll()

	updateItem("999", "Ghost")
}
