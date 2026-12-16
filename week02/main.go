package main

import (
	"catalogapp/catalog"
	"fmt"
)

func main() {
	book1 := catalog.Book{
		ID:     1,
		Title:  "Learning Go",
		Author: "Jon Bodner",
		Year:   2024,
	}

	fmt.Printf("%+v\n", book1)

	book2 := catalog.Book{
		ID:    2,
		Title: "Let's Go",
	}
	fmt.Printf("%+v\n", book2)

}
