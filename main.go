package main

import (
	"fmt"
)

func main() {
	FileProgram{}.Run()

	err := numberIsTwo(3)
	fmt.Println(err)
}

func numberIsTwo(number int) error {
	if(number == 2) {
		return nil
	}

	return fmt.Errorf("%v не 2", number)
}

type NewError struct {
	field int
}


func (err NewError) Error() string {
	return fmt.Sprintf("%v не 2", err.field)
}
