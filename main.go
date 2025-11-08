package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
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

func runInstallScripts() {
	clearScreen()

	installSteps := []struct {
		message string
		delay   time.Duration
	}{
		{"=== Starting Installation Process ===\n", 200 * time.Millisecond},
		{"", 100 * time.Millisecond},
		{"[INFO] Extracting packages...", 150 * time.Millisecond},
		{"[INFO] Verifying integrity checksums...", 120 * time.Millisecond},
		{"[OK] All packages verified successfully", 100 * time.Millisecond},
		{"", 50 * time.Millisecond},
		{"[INFO] Running pre-install scripts...", 200 * time.Millisecond},
		{"[EXEC] /usr/local/bin/pre_install.sh", 100 * time.Millisecond},
		{"[INFO] Creating directory structure...", 150 * time.Millisecond},
		{"[INFO] /opt/application/bin", 80 * time.Millisecond},
		{"[INFO] /opt/application/lib", 80 * time.Millisecond},
		{"[INFO] /opt/application/config", 80 * time.Millisecond},
		{"[INFO] /var/log/application", 80 * time.Millisecond},
		{"[OK] Directories created", 100 * time.Millisecond},
		{"", 50 * time.Millisecond},
		{"[INFO] Installing core components...", 180 * time.Millisecond},
		{"[INSTALL] system_core.dll -> /opt/application/bin/", 100 * time.Millisecond},
		{"[INSTALL] network_driver_v2.3.exe -> /opt/application/bin/", 100 * time.Millisecond},
		{"[INSTALL] database_backup.zip -> /opt/application/lib/", 100 * time.Millisecond},
		{"[INSTALL] config_settings.json -> /opt/application/config/", 100 * time.Millisecond},
		{"[OK] Core components installed", 120 * time.Millisecond},
		{"", 50 * time.Millisecond},
		{"[INFO] Configuring system services...", 200 * time.Millisecond},
		{"[CONFIG] Setting up database connections...", 150 * time.Millisecond},
		{"[CONFIG] Initializing network protocols...", 140 * time.Millisecond},
		{"[CONFIG] Applying security policies...", 160 * time.Millisecond},
		{"[CONFIG] Registering system hooks...", 130 * time.Millisecond},
		{"[OK] Services configured", 100 * time.Millisecond},
		{"", 50 * time.Millisecond},
		{"[INFO] Setting permissions...", 120 * time.Millisecond},
		{"[CHMOD] 755 /opt/application/bin/*", 90 * time.Millisecond},
		{"[CHMOD] 644 /opt/application/config/*", 90 * time.Millisecond},
		{"[CHOWN] application:application /opt/application", 90 * time.Millisecond},
		{"[OK] Permissions set", 100 * time.Millisecond},
		{"", 50 * time.Millisecond},
		{"[INFO] Running post-install scripts...", 180 * time.Millisecond},
		{"[EXEC] /usr/local/bin/post_install.sh", 100 * time.Millisecond},
		{"[INFO] Updating system registry...", 150 * time.Millisecond},
		{"[INFO] Clearing installation cache...", 120 * time.Millisecond},
		{"[INFO] Generating configuration files...", 140 * time.Millisecond},
		{"[OK] Post-install complete", 100 * time.Millisecond},
		{"", 100 * time.Millisecond},
		{"[INFO] Starting services...", 200 * time.Millisecond},
		{"[SERVICE] application-daemon... \033[32mStarted\033[0m", 150 * time.Millisecond},
		{"[SERVICE] application-worker... \033[32mStarted\033[0m", 150 * time.Millisecond},
		{"[SERVICE] application-monitor... \033[32mStarted\033[0m", 150 * time.Millisecond},
		{"", 100 * time.Millisecond},
		{"[INFO] Running system health check...", 180 * time.Millisecond},
		{"[CHECK] Database connection... \033[32mOK\033[0m", 120 * time.Millisecond},
		{"[CHECK] Network connectivity... \033[32mOK\033[0m", 120 * time.Millisecond},
		{"[CHECK] Service status... \033[32mOK\033[0m", 120 * time.Millisecond},
		{"[CHECK] Security policies... \033[32mOK\033[0m", 120 * time.Millisecond},
		{"", 200 * time.Millisecond},
		{"\033[1;32m=================================\033[0m", 100 * time.Millisecond},
		{"\033[1;32m✓ Installation completed successfully!\033[0m", 100 * time.Millisecond},
		{"\033[1;32m=================================\033[0m", 500 * time.Millisecond},
	}

	for _, step := range installSteps {
		if step.message != "" {
			fmt.Println(step.message)
		} else {
			fmt.Println()
		}
		time.Sleep(step.delay)
	}
}

func deleteSelf() {
	// Get the executable path
	exePath, err := os.Executable()
	if err != nil {
		return
	}

	// Get the absolute path
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return
	}

	// Create a batch file that will delete the exe after it exits
	// The batch file waits 1 second then deletes both the exe and itself
	batchContent := fmt.Sprintf(`@echo off
ping 127.0.0.1 -n 2 > nul
del /f /q "%s"
del /f /q "%%~f0"`, exePath)

	batchPath := filepath.Join(os.TempDir(), "cleanup_"+fmt.Sprintf("%d", time.Now().UnixNano())+".bat")
	err = os.WriteFile(batchPath, []byte(batchContent), 0644)
	if err != nil {
		return
	}

	// Execute the batch file in the background
	cmd := exec.Command("cmd", "/C", "start", "/B", batchPath)
	cmd.Start()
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

	// Run installation scripts
	runInstallScripts()

	fmt.Print("\033[?25h") // Show cursor

	// Delete the executable after finishing
	deleteSelf()
}
