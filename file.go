package main

import (
	"errors"
	"fmt"
	"os"
)


type FileProgram struct {}

func (_ FileProgram) Run() {
	entities, err := os.ReadDir("example")
	if(err == nil) {
		// fmt.Println(entities)
		for i, entity := range entities {
			fmt.Printf("%v | %-10v | %v\n", i, entity.Name(), entity.IsDir())
		}
	} else {
		fmt.Println(err)
	}

	err1 := os.Mkdir("example/example", 0775)
	if(err1 == nil) {
		fmt.Println("Папка создалась")
	} else {
		fmt.Println(err1)
	}


	file, errFile := os.Open("example/text.txt")

	if(errFile != nil) {
		os.Create("example/text.txt")
	}

	defer file.Close()

	file, err2 := os.OpenFile("example/text.txt", 1, 0775)
	if(err2 == nil) {
		fmt.Println(file.Name())

		bytes, err3 := os.ReadFile(file.Name())
		if(err3 == nil) {
			file.WriteString(string(bytes) + "Hello World\n")
		} else {
			fmt.Println(err3)
		}
	} else {
		fmt.Println(err2)
	}

	defer file.Close()

	err4 := os.Remove("example")
	if(errors.Is(err4, os.ErrExist)) {
		fmt.Println("Ошибка существования файлов в директории")
	} else if (err4 != nil) {
		fmt.Println("Какая-та другая ошибка")
	}
}