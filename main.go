package main

import (
	"fmt"
	"math/rand"
	"time"
)

const (
	speed         = 10 * time.Microsecond
	charsPerPrint = 1
)

var chars = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*()_+-=[]{}|;:',.<>?/`~")

func randomChar() rune {
	return chars[rand.Intn(len(chars))]
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// Just rapidly print characters
	for {
		for i := 0; i < charsPerPrint; i++ {
			fmt.Print(string(randomChar()))
		}
		time.Sleep(speed)
	}
}
