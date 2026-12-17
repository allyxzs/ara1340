package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func printCuration(c Curation, lang string) {
	titles := map[string]string{
		"en": "ARA 1340 — Classic Cinema Curator (demo, 2026-12-17)",
		"pt": "ARA 1340 — Curador de Cinema Clássico (demo, 2026-12-17)",
		"es": "ARA 1340 — Curador de Cine Clásico (demo, 2026-12-17)"}
	fmt.Println(titles[lang])
	fmt.Printf("budget %d min · used %d · remaining %d · catalog %d · mean importance %.2f · diversity %.1f\n",
		c.BudgetMinutes, c.UsedMinutes, c.RemainingMinutes, c.CatalogSize, c.MeanImportance, c.DiversityScore)
	for _, p := range c.Program {
		fmt.Printf("- %d  %-24s %-18s %-8s %-10s %3d min  copy %-9s imp %.1f  score %.2f\n",
			p.Year, p.Title, p.Director, p.Country, p.Genre, p.DurationMin, p.CopyState, p.Importance, p.Score)
	}
	fmt.Printf("decades %v · genres %s · countries %s\n", c.DecadesCovered,
		strings.Join(c.GenresCovered, ","), strings.Join(c.CountriesCovered, ","))
	fmt.Printf("gaps: missing decades %v · missing genres %s · thin decades %v\n",
		c.MissingDecades, strings.Join(c.MissingGenres, ","), c.ThinDecades)
	fmt.Println("restoration queue:")
	for _, r := range c.RestorationQueue {
		fmt.Printf("  ! %d %-24s copy %-9s imp %.1f priority %.2f\n", r.Year, r.Title, r.CopyState, r.Importance, r.Priority)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1340 1.0.0")
	case "demo":
		c, err := Curate(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printCuration(c, lang)
	case "curate", "curar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1340 curate exemplo/catalogo.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req CurateRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		c, err := Curate(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printCuration(c, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRequest())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | curate <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
