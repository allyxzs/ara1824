package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var titles = map[string]string{
	"en": "ARA 1824 — Sailing Passage Planner (demo, 2026-12-18)",
	"pt": "ARA 1824 — Planejador de Travessia à Vela (demo, 2026-12-18)",
	"es": "ARA 1824 — Planificador de Travesía a Vela (demo, 2026-12-18)",
}

func printResult(res Result, lang string) {
	fmt.Println(titles[lang])
	for _, r := range res.Rows {
		fmt.Printf("- %-16s %5.1f nm  %-16s eff %4.2f kn  %5.2f h  %s\n",
			r.Name, r.DistanceNM, r.PointOfSail, r.EffKn, r.Hours, r.Status)
	}
	for _, m := range res.Metrics {
		fmt.Printf("%s=%g%s  ", m.Key, m.Value, m.Unit)
	}
	fmt.Printf("\nverdict=%s warnings=%v\n", res.Verdict, res.Warnings)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && titles[args[i+1]] != "" {
			lang = args[i+1]
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1824 1.0.0")
	case "demo":
		res, err := Analyze(DemoInput())
		if err != nil {
			fail(err)
		}
		printResult(res, lang)
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1824 plan exemplo/passagem.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var in PlanInput
		if err := json.Unmarshal(raw, &in); err != nil {
			fail(err)
		}
		res, err := Analyze(in)
		if err != nil {
			fail(err)
		}
		printResult(res, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fail(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version [--lang en|pt|es]")
		os.Exit(2)
	}
}
