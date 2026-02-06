package main

import (
	"fmt"
	"strings"
)

var GlobalVar = "I am global"
var GlobalCount = 1

func init() {
	GlobalVar = strings.ToUpper(GlobalVar)
}

func main() {
	msg := strings.Join([]string{GlobalVar, "READY"}, " ")
	if GlobalCount > 0 {
		fmt.Println(msg)
	}
}

func Add(a, b int) int {
	return a + b
}
