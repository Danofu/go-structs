package main

import "fmt"

type contactInfo struct {
	email   string
	zipCode string
}

type person struct {
	givenName  string
	familyName string
	contactInfo
}

func main() {
	john := person{
		givenName:  "John",
		familyName: "Doe",
		contactInfo: contactInfo{
			email:   "john.doe@gmail.com",
			zipCode: "00-000",
		},
	}

	johnPointer := &john
	johnPointer.updateGivenName("Johnny")
	john.print()
}

func (p *person) updateGivenName(newGivenName string) {
	(*p).givenName = newGivenName
}

func (p person) print() {
	fmt.Printf("%+v", p)
}
