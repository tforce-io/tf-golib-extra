package main

import (
	"fmt"
	"os"

	tftea "github.com/tforce-io/tf-golib-extra/tftea-v2"
)

var selectLabels = []string{
	"Color Scheme",
	"Font Size",
	"Tab Width",
	"Line Endings",
}

var selectOptions = [][]string{
	{"Dark", "Light", "High Contrast"},
	{"Small", "Medium", "Large"},
	{"2", "4", "8"},
	{"LF", "CRLF"},
}

func main() {
	panel := tftea.NewSelectPanel().
		WithLabel("Configure your editor settings:").
		WithSelectWidth(16).
		WithOptionWidth(12).
		WithHotkey(true)

	for i, label := range selectLabels {
		panel = panel.WithSelect(label, selectOptions[i])
	}

	chosen, err := panel.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println()
	for i, label := range selectLabels {
		optionIndex := chosen[i]
		optionLabel := selectOptions[i][optionIndex]
		fmt.Printf("%-14s: %s\n", label, optionLabel)
	}
}
