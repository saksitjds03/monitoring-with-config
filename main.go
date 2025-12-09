package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// --- Structs สำหรับอ่าน JSON ---
type ConfigFile struct {
	IntervalSeconds int          `json:"interval_seconds"`
	Targets         []TargetItem `json:"targets"`
}

type TargetItem struct {
	Type  string `json:"type"`  // ping, http, process
	Name  string `json:"name"`  // ชื่อเล่น (เช่น Alert Service)
	Value string `json:"value"` // ค่าจริง (IP, URL, Process Name)
}

type MonitorResult struct {
	Target    string
	Status    bool
	Message   string
	Timestamp time.Time
}

func main() {
	// 1. โหลด Config ครั้งแรก
	config, err := loadConfig("config.json")
	if err != nil {
		fmt.Println("Error loading config.json:", err)
		fmt.Println("Press Enter to exit...")
		fmt.Scanln()
		return
	}

	interval := time.Duration(config.IntervalSeconds) * time.Second
	fmt.Println("Loaded configuration successfully.")

	// 2. เริ่ม Loop ทำงาน (Goroutine)
	go func() {
		for {
			// ล้างหน้าจอและแสดงผล
			clearScreen()
			fmt.Println("--- Monitoring Agent ---")
			fmt.Printf("Last Update: %s | Interval: %ds\n", time.Now().Format("15:04:05"), config.IntervalSeconds)

			runChecks(config)

			fmt.Println("\nPress Enter to exit...")

			// รอเวลาก่อนรอบถัดไป
			time.Sleep(interval)

			// Hot Reload: แอบโหลด Config ใหม่เงียบๆ (ถ้าไฟล์เปลี่ยน รอบหน้าจะอัปเดตเอง)
			newConfig, err := loadConfig("config.json")
			if err == nil {
				config = newConfig
				interval = time.Duration(config.IntervalSeconds) * time.Second
			}
		}
	}()

	// รอรับ Enter เพื่อปิด
	fmt.Scanln()
}

// ฟังก์ชันแยกประเภทและแสดงผลแบบเดิม (Group List)
func runChecks(cfg ConfigFile) {
	// Group 1: Network (Ping)
	fmt.Println("\n[1. Network Check]")
	for _, item := range cfg.Targets {
		if item.Type == "ping" {
			printResult(item.Name, CheckPing(item.Value))
		}
	}

	// Group 2: HTTP Services
	fmt.Println("\n[2. HTTP Service Check]")
	for _, item := range cfg.Targets {
		if item.Type == "http" {
			printResult(item.Name, CheckHTTP(item.Value))
		}
	}

	// Group 3: Processes
	fmt.Println("\n[3. Process Check]")
	for _, item := range cfg.Targets {
		if item.Type == "process" {
			printResult(item.Name, CheckProcess(item.Value))
		}
	}
}

// ฟังก์ชันแสดงผลบรรทัดเดียว (Style เดิม)
func printResult(name string, res MonitorResult) {
	statusIcon := "❌ DOWN"
	if res.Status {
		statusIcon = "✅ UP"
	}
	// แสดงชื่อ (Name จาก JSON) แทน URL ยาวๆ เพื่อความสะอาดตา
	fmt.Printf("%-30s | %s | %s\n", name, statusIcon, res.Message)
}

// ฟังก์ชันโหลด JSON
func loadConfig(filename string) (ConfigFile, error) {
	var config ConfigFile
	file, err := os.ReadFile(filename)
	if err != nil {
		return config, err
	}
	err = json.Unmarshal(file, &config)
	return config, err
}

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
