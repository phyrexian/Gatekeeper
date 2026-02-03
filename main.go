package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		fmt.Fprintln(os.Stderr, "Error: No input detected on stdin.")
		os.Exit(1)
	}

	var content strings.Builder
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		content.WriteString(scanner.Text() + "\n")
	}
	scriptBody := content.String()

	fmt.Fprintln(os.Stderr, "\n"+strings.Repeat("=", 60))
	fmt.Fprintln(os.Stderr, "REVIEW REQUESTED: PENDING SCRIPT EXECUTION")
	fmt.Fprintln(os.Stderr, strings.Repeat("=", 60))

	fmt.Fprintf(os.Stderr, "\n%s\n", scriptBody)

	fmt.Fprintln(os.Stderr, strings.Repeat("-", 60))
	fmt.Fprintln(os.Stderr, "=-=-=-= CRITICAL WARNING & DISCLAIMER =-=-=-=")
	fmt.Fprintln(os.Stderr, "1. You must read and understand every line of the script above.")
	fmt.Fprintln(os.Stderr, "2. Executing unknown scripts can cause data loss or system instability.")
	fmt.Fprintln(os.Stderr, "3. By confirming, you accept full responsibility for the outcome.")
	fmt.Fprintln(os.Stderr, strings.Repeat("-", 60))

	if askConfirmation() {
		fmt.Print(scriptBody)
		os.Exit(0)
	} else {
		fmt.Fprintln(os.Stderr, "Execution declined. Aborting.")
		os.Exit(1)
	}
}

func askConfirmation() bool {
	tty, err := os.Open("/dev/tty")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening terminal: %v\n", err)
		os.Exit(1)
	}
	defer tty.Close()

	reader := bufio.NewReader(tty)
	fmt.Fprint(os.Stderr, "\nDo you wish to proceed? (type 'yes' to confirm): ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))

	return input == "yes"
}
