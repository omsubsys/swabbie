package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

func main() {
	os.Exit(command(os.Args[1:]))
}

func command(args []string) int {
	if len(args) == 0 {
		usage()
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		usage()
		return 0
	case "validate":
		if len(args) != 2 {
			return failure(fmt.Errorf("usage: swabbie validate SCENARIO.json"))
		}
		s, err := loadScenario(args[1])
		if err != nil {
			return failure(err)
		}
		fmt.Printf("%s: valid (%d criteria, %d actions)\n", s.ID, len(s.Criteria), s.MaxActions)
		return 0
	case "check-files":
		return checkCommand(args[1:])
	case "run":
		return failure(fmt.Errorf("run a scenario in Codex Desktop with $swabbie; see README.md"))
	default:
		usage()
		return 2
	}
}

func checkCommand(args []string) int {
	flags := flag.NewFlagSet("check-files", flag.ContinueOnError)
	phase := flags.String("phase", "", "before: verify outputs are absent; after: verify exact bytes")
	path := flags.String("root", "", "local fixture directory containing expected outputs")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 1 || (*phase != "before" && *phase != "after") || *path == "" {
		return failure(fmt.Errorf("usage: swabbie check-files -phase before|after -root DIR SCENARIO.json"))
	}
	s, err := loadScenario(flags.Arg(0))
	if err != nil {
		return failure(err)
	}
	root, err := os.OpenRoot(*path)
	if err != nil {
		return failure(err)
	}
	defer root.Close()

	results, code := checkFiles(root, s.VerifyFiles, *phase)
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		return failure(err)
	}
	return code
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: swabbie validate SCENARIO.json | swabbie check-files [flags] SCENARIO.json")
}

func failure(err error) int {
	fmt.Fprintln(os.Stderr, "swabbie:", err)
	return 2
}
