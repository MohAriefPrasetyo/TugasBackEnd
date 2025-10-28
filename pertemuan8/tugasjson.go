package main

import (
	"encoding/json"
	"fmt"
)

// NOMOR 1: Struct Mahasiswa dengan JSON tags
type Mahasiswa struct {
	Id     string `json:"id"`
	Name   string `json:"name"`
	Nim    string `json:"nim"`
	Gender string `json:"gender"`
}

// NOMOR 2: Fungsi decode JSON ke struct
func decodeJSON(jsonString string, m *Mahasiswa) error {
	return json.Unmarshal([]byte(jsonString), m)
}

// NOMOR 3: Fungsi encode struct ke JSON
func encodeJSON(m *Mahasiswa) (string, error) {
	jsonBytes, err := json.Marshal(m)
	return string(jsonBytes), err
}

func main() {
	// NOMOR 4: Decode JSON
	jsonData := `{"id": "1", "name": "Abdul", "nim": "121212", "gender": "male"}`
	
	var mhs Mahasiswa
	err := decodeJSON(jsonData, &mhs)
	if err != nil {
		fmt.Println("Error decode:", err)
		return
	}

	fmt.Println("Hasil Decode:")
	fmt.Printf("ID: %s, Name: %s, NIM: %s, Gender: %s\n", 
		mhs.Id, mhs.Name, mhs.Nim, mhs.Gender)

	// NOMOR 5: Encode 5 data mahasiswa
	data := []Mahasiswa{
		{Id: "1", Name: "Jhon", Nim: "55121", Gender: "male"},
		{Id: "2", Name: "Fiqhy", Nim: "55122", Gender: "female"},
		{Id: "3", Name: "Alex", Nim: "55123", Gender: "male"},
		{Id: "4", Name: "James", Nim: "55124", Gender: "female"},
		{Id: "5", Name: "Dodi", Nim: "55125", Gender: "male"},
	}

	fmt.Println("\nHasil Encode:")
	for i, m := range data {
		jsonResult, err := encodeJSON(&m)
		if err != nil {
			fmt.Printf("Error encode data %d: %v\n", i+1, err)
		} else {
			fmt.Printf("Data %d: %s\n", i+1, jsonResult)
		}
	}
}