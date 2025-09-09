// mapstore.go
package main

import "fmt"

// Package-level variable
var data map[string]string

// init initializes the map
func init() {
	data = make(map[string]string)
}

// addItem adds a new item to the map
func addItem(k, v string) {
	if _, exists := data[k]; exists {
		fmt.Println("Key already exists. Use updateItem to change the value.")
		return
	}
	data[k] = v
	fmt.Println("Item added:", k, "=>", v)
	fmt.Println("\n")
}

// updateItem updates an existing item in the map
func updateItem(k, v string) {
	if _, exists := data[k]; !exists {
		fmt.Println("Key does not exist. Use addItem to add it.")
		fmt.Println("\n")
		return
	}
	data[k] = v
	fmt.Println("Item updated:", k, "=>", v)
	fmt.Println("\n")
}

// getById fetches a value by key
func getById(k string) {
	if val, exists := data[k]; exists {
		fmt.Println("Found:", k, "=>", val)
		fmt.Println("\n")
	} else {
		fmt.Println("Key not found:", k)
		fmt.Println("\n")
	}
}

// getAll prints all key-value pairs
func getAll() {
	fmt.Println("All data in map:")
	fmt.Println("\n")
	for k, v := range data {
		fmt.Println(k, "=>", v)
	}
}

// deleteItem deletes a key-value pair
func deleteItem(k string) {
	if _, exists := data[k]; exists {
		delete(data, k)
		fmt.Println("Deleted item with key:", k)
		fmt.Println("\n")
	} else {
		fmt.Println("Key not found:", k)
		fmt.Println("\n")
	}
}
