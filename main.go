package main

import "fmt"

type Person struct {
    name  string
    age   int
    email string
}

func (p Person) printDetails() {
	fmt.Println(p.name)
	fmt.Println(p.age)
	fmt.Println(p.email)
}

func main(){
person:=Person{
		name:"sawad",
		age:20,
		email:"sawadympes@gmail.com",
	}
	person.printDetails()
}