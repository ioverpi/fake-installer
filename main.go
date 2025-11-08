package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"golang.org/x/term"
)

const (
	numStreams = 20
	streamLen  = 30
	speed      = 5 * time.Millisecond
)

var chars = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*()_+-=[]{}|;:',.<>?/`~")

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func hideCursor() {
	fmt.Print("\033[?25l")
}

func showCursor() {
	fmt.Print("\033[?25h")
}

func moveCursor(row, col int) {
	fmt.Printf("\033[%d;%dH", row, col)
}

func randomChar() rune {
	return chars[rand.Intn(len(chars))]
}

func getTerminalSize() (width, height int) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		// Default size if detection fails
		return 80, 24
	}
	return width, height
}

func streamLine(row int, width int, done chan bool) {
	// Pre-generate random characters for this stream
	chars := make([]rune, streamLen)

	for {
		select {
		case <-done:
			return
		default:
			// Stream characters across the row
			for col := 0; col < width+streamLen; col++ {
				// Regenerate characters for variation
				for i := 0; i < streamLen; i++ {
					chars[i] = randomChar()
				}

				// Build the entire line in a string builder
				var line strings.Builder
				line.Grow(width * 20) // Pre-allocate space

				for pos := 0; pos < width; pos++ {
					offset := col - pos
					if offset >= 0 && offset < streamLen {
						// Character is part of the stream
						if offset == 0 {
							// Head of the stream - bright
							line.WriteString("\033[1;32m")
							line.WriteRune(chars[offset])
							line.WriteString("\033[0m")
						} else if offset < streamLen/3 {
							// Near head - bright green
							line.WriteString("\033[32m")
							line.WriteRune(chars[offset])
							line.WriteString("\033[0m")
						} else if offset < 2*streamLen/3 {
							// Middle - dimmer
							line.WriteString("\033[2;32m")
							line.WriteRune(chars[offset])
							line.WriteString("\033[0m")
						} else {
							// Tail - very dim
							line.WriteString("\033[2;32m")
							line.WriteRune(chars[offset])
							line.WriteString("\033[0m")
						}
					} else {
						// Empty space
						line.WriteRune(' ')
					}
				}

				// Move cursor once and print entire line
				moveCursor(row, 1)
				fmt.Print(line.String())

				time.Sleep(speed)
			}

			// Clear the line
			moveCursor(row, 1)
			fmt.Print(strings.Repeat(" ", width))

			// Small pause before restarting
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	clearScreen()
	hideCursor()
	defer showCursor()

	width, height := getTerminalSize()
	done := make(chan bool)

	// Use actual terminal height, but cap at numStreams
	streams := numStreams
	if height-2 < streams {
		streams = height - 2 // Leave room for top/bottom
	}

	// Catch Ctrl+C to clean up
	go func() {
		var input string
		fmt.Scanln(&input)
		close(done)
	}()

	// Start multiple streams on different rows
	for i := 0; i < streams; i++ {
		row := i + 2 // Start at row 2 to leave top row clear
		// Stagger the start times
		time.Sleep(50 * time.Millisecond)
		go streamLine(row, width, done)
	}

	// Run for a while or until interrupted
	time.Sleep(60 * time.Second)
	close(done)

	// Clean up
	clearScreen()
	showCursor()
}
