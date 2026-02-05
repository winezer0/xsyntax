package main

type Person struct {
	Name string
	Age  int
}

func (p *Person) Greet() string {
	return "Hello, " + p.Name
}

func NewPerson(name string) *Person {
	return &Person{Name: name, Age: 0}
}
