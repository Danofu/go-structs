package main

import "fmt"

type contactInfo struct {
	email   string
	zipCode string
}

type person struct {
	givenName  string
	familyName string
	contact    contactInfo
}

func main() {
	john := person{
		givenName:  "John",
		familyName: "Doe",
		contact: contactInfo{
			email:   "john.doe@gmail.com",
			zipCode: "00-000",
		},
	}
	fmt.Printf("%+v", john)
}
