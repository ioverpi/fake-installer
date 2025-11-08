package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"golang.org/x/term"
)

var fileNames = []string{
	"system_core.dll",
	"network_driver_v2.3.exe",
	"database_backup.zip",
	"config_settings.json",
	"user_profiles.db",
	"application_data.tar.gz",
	"security_patch_latest.msi",
	"media_library.dat",
	"cache_store.bin",
	"log_archive_2024.7z",
	"encryption_keys.pem",
	"server_certificates.crt",
	"package_dependencies.pkg",
	"resource_bundle.bundle",
	"firmware_update_v5.2.bin",
}

type Download struct {
	filename string
	totalMB  float64
	progress float64
	speedMB  float64
	done     bool
}

func formatSpeed(speedMB float64) string {
	if speedMB >= 1.0 {
		return fmt.Sprintf("%.2f MB/s", speedMB)
	}
	return fmt.Sprintf("%.0f KB/s", speedMB*1024)
}

func formatSize(mb float64) string {
	if mb >= 1024 {
		return fmt.Sprintf("%.2f GB", mb/1024)
	}
	return fmt.Sprintf("%.2f MB", mb)
}

func drawProgressBar(progress float64, width int) string {
	filled := int(progress * float64(width))
	if filled > width {
		filled = width
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	return fmt.Sprintf("[%s] %3.0f%%", bar, progress*100)
}

func getTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 80 // Default width
	}
	return width
}

func clearScreen() {
	fmt.Print("\033[2J")   // Clear entire screen
	fmt.Print("\033[H")    // Move cursor to home position
}

func runDownloadSession(sessionNum int) {
	// Clear the screen first
	clearScreen()

	// Create multiple fake downloads
	numDownloads := 5 + rand.Intn(5)
	downloads := make([]*Download, numDownloads)

	for i := 0; i < numDownloads; i++ {
		downloads[i] = &Download{
			filename: fileNames[rand.Intn(len(fileNames))],
			totalMB:  float64(rand.Intn(200) + 50),
			progress: 0,
			speedMB:  float64(rand.Intn(50)+20),
			done:     false,
		}
	}

	fmt.Printf("=== Download Session %d ===\n\n", sessionNum)
	fmt.Println("Initializing download manager...")
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Connecting to servers...")
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("Starting %d downloads...\n\n", numDownloads)
	time.Sleep(100 * time.Millisecond)

	// Get terminal width
	termWidth := getTerminalWidth()

	// Main download loop
	for {
		allDone := true

		// Clear previous output
		fmt.Print("\033[H")
		fmt.Printf("=== Download Session %d ===\n\n", sessionNum)

		for i, dl := range downloads {
			if !dl.done {
				// Randomly vary the speed a bit
				speedVariation := (rand.Float64() - 0.5) * 5.0
				dl.speedMB = dl.speedMB + speedVariation
				if dl.speedMB < 10 {
					dl.speedMB = 10
				}

				// Update progress (much faster increment)
				increment := dl.speedMB / dl.totalMB * 0.3
				dl.progress += increment

				if dl.progress >= 1.0 {
					dl.progress = 1.0
					dl.done = true
				} else {
					allDone = false
				}
			}

			// Display download info
			status := "Downloading"
			if dl.done {
				status = "\033[32mCompleted  \033[0m"
			}

			fmt.Printf("%d. %s\n", i+1, dl.filename)
			fmt.Printf("   %s  %s / %s  %s\n",
				status,
				formatSize(dl.progress*dl.totalMB),
				formatSize(dl.totalMB),
				formatSpeed(dl.speedMB))

			// Calculate progress bar width (terminal width - indent - brackets - percentage)
			barWidth := termWidth - 3 - 4 - 5 // "   " + "[]" + " xxx%"
			if barWidth < 10 {
				barWidth = 10
			}
			fmt.Printf("   %s\n\n", drawProgressBar(dl.progress, barWidth))
		}

		if allDone {
			fmt.Println("\n\033[32m✓ All downloads completed successfully!\033[0m")
			time.Sleep(1 * time.Second)
			break
		}

		time.Sleep(20 * time.Millisecond)
	}
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// Hide cursor
	fmt.Print("\033[?25l")
	defer fmt.Print("\033[?25h")

	// Run three download sessions
	for session := 1; session <= 3; session++ {
		runDownloadSession(session)
	}

	clearScreen()
	fmt.Println("\033[32m✓✓✓ All download sessions completed! ✓✓✓\033[0m")
	fmt.Print("\033[?25h") // Show cursor
}
