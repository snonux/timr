package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"git.buetow.org/timr/internal/ascii"
	"git.buetow.org/timr/internal/live"
	"git.buetow.org/timr/internal/timer"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	output, err := runCommand(os.Args)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	fmt.Println(output)
}

func runCommand(args []string) (string, error) {
	if len(args) < 2 {
		printUsage()
		return "", fmt.Errorf("no command specified")
	}

	var err error
	var output string

	switch args[1] {
	case "start":
		output, err = startTimer()
	case "cont", "continue":
		output, err = continueTimer()
	case "stop", "pause":
		output, err = timer.StopTimer()
	case "status":
		if len(args) > 2 {
			switch args[2] {
			case "raw":
				output, err = timer.GetRawStatus()
			case "rawm":
				output, err = timer.GetRawMinutesStatus()
			default:
				printUsage()
				return "", fmt.Errorf("unknown status command: %s", args[2])
			}
		} else {
			output, err = timer.GetStatus()
		}
	case "reset":
		output, err = timer.ResetTimer()
	case "prompt":
		output, err = timer.GetPromptStatus()
	case "track":
		if len(args) < 3 {
			printUsage()
			return "", fmt.Errorf("track command requires a description")
		}
		// Join all arguments after "track" as the description
		description := strings.Join(args[2:], " ")
		output, err = timer.TrackTime(description)
	case "live":
		// Parse optional font flag
		var font string
		if len(args) > 2 && (args[2] == "--font" || args[2] == "-f") {
			if len(args) > 3 {
				font = args[3]
			}
		} else {
			// Select a random font if no argument is given
			rand.Seed(time.Now().UnixNano())
			font = ascii.AllFonts[rand.Intn(len(ascii.AllFonts))]
		}
		p := tea.NewProgram(live.NewModel(font))
		if err := p.Start(); err != nil {
			return "", err
		}
		return "", nil
	default:
		printUsage()
		return "", fmt.Errorf("unknown command: %s", args[1])
	}

	if err != nil {
		return "", err
	}
	return output, nil
}

// startTimer starts the timer, which continues it if it already has time on it.
//
// startTimer and continueTimer are functions instead of inline cases in
// runCommand because they need local errors: declared there with :=, these would
// shadow the err that runCommand checks and hide a failure to save the timer.
func startTimer() (string, error) {
	elapsed, err := elapsedSeconds()
	if err != nil {
		return "", err
	}
	return timer.StartTimer(elapsed > 0)
}

// continueTimer starts the timer again, but only if it already has time on it.
func continueTimer() (string, error) {
	elapsed, err := elapsedSeconds()
	if err != nil {
		return "", err
	}
	if elapsed <= 0 {
		return "Timer is at 0, cannot continue.", nil
	}
	return timer.StartTimer(true)
}

// elapsedSeconds returns the time on the timer, including a running session.
func elapsedSeconds() (float64, error) {
	rawStatus, err := timer.GetRawStatus()
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(rawStatus, 64)
}

func printUsage() {
	fmt.Println("Usage: timr <start|continue|stop|pause|status|reset|live|prompt|track <description>>")
	fmt.Println("  live [-f|--font <font>]  : Show live timer with optional font (doom, mono12, rebel, ansi, ansiShadow)")
}
