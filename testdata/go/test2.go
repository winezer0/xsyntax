package main

import "strings"

type Person struct {
	Name string
	Age  int
}

func (p *Person) Greet() string {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = "Guest"
	}
	return "Hello, " + name
}

func (p *Person) SetAge(age int) {
	if age < 0 {
		p.Age = 0
		return
	}
	p.Age = age
}

func NewPerson(name string) *Person {
	return &Person{Name: name, Age: 0}
}
