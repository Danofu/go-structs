package main

import "fmt"

type person struct {
	givenName  string
	familyName string
}

func main() {
	var john person

	john.givenName = "John"
	john.familyName = "Doe"

	fmt.Println(john)
	fmt.Printf("%+v", john)
}
