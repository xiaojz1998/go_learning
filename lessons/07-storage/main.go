package main

import (
	"fmt"
	"log"

	"github.com/xiaojz1998/go_learning/lessons/07-storage/store"
)

func main() {
	fs, err := store.NewFileStore("notes.json")
	if err != nil {
		log.Fatal(err)
	}

	if err := fs.Add(store.Note{Title: "repository", Body: "storage can be abstracted"}); err != nil {
		log.Fatal(err)
	}

	fmt.Println("notes:", fs.List())
}
