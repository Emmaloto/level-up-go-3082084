package main

import (
	"log"
	"strings"
	"time"
)

const delay = 700 * time.Millisecond

// print outputs a message and then sleeps for a pre-determined amount
func print(msg string) {
	log.Println(msg)
	time.Sleep(delay)
}

// slowDown takes the given string and repeats its characters
// according to their index in the string.
func slowDown(msg string) {
	slowedString := ""
	words := strings.Split(msg, " ")
	for _, word := range words {
		slowWord := ""
		for i, cha := range word {
			slowWord += strings.Repeat(string(cha), i+1)
		}
		slowedString += " " + slowWord
	}

	print(slowedString)
}

func main() {
	msg := "Time to learn about Go strings!"
	slowDown(msg)
}
