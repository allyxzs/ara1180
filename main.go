package main

import (
	"fmt"
	"os"
)

func printSummary(s Summary, lang string, demoMode bool) {
	title := "Grief Companion"
	tail := fmt.Sprintf("mean mood %.2f · mean energy %.2f · mean sleep %.2fh · streak %dd · support on %d/%d days",
		s.MeanMood, s.MeanEnergy, s.MeanSleep, s.Streak, s.SupportDays, s.Count)
	switch lang {
	case "pt":
		title = "Companheiro de Luto"
		tail = fmt.Sprintf("humor médio %.2f · energia média %.2f · sono médio %.2fh · sequência %dd · apoio em %d/%d dias",
			s.MeanMood, s.MeanEnergy, s.MeanSleep, s.Streak, s.SupportDays, s.Count)
	case "es":
		title = "Compañero de Duelo"
		tail = fmt.Sprintf("ánimo medio %.2f · energía media %.2f · sueño medio %.2fh · racha %dd · apoyo en %d/%d días",
			s.MeanMood, s.MeanEnergy, s.MeanSleep, s.Streak, s.SupportDays, s.Count)
	}
	if demoMode {
		fmt.Printf("ARA 1180 — %s (demo, 2026-12-17)\n", title)
	} else {
		fmt.Printf("ARA 1180 — %s\n", title)
	}
	for _, it := range s.Items {
		fmt.Printf("- %-28s %s  %s\n", it.Label, it.Value, it.Detail)
	}
	fmt.Println(tail)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	rest := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			rest = append(rest, args[i])
		}
	}
	cmd := "demo"
	if len(rest) > 0 {
		cmd = rest[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1180 1.0.0")
	case "demo":
		printSummary(demo(), lang, true)
	case "review":
		if len(rest) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1180 review <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(rest[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := analyzeJSON(string(data))
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		printSummary(s, lang, false)
	case "grafico":
		svg := grafico(demo())
		if len(rest) > 1 {
			if err := os.WriteFile(rest[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1180 [demo|review <file.json>|grafico [path]|serve|--version] [--lang en|pt|es]")
		os.Exit(1)
	}
}
