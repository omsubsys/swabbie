package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	os.Exit(command(ctx, os.Args[1:]))
}

func command(ctx context.Context, args []string) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		usage()
		return 0
	}
	if len(args) == 0 {
		usage()
		return 2
	}
	switch args[0] {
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
	case "run":
		code, err := runCommand(ctx, args[1:])
		if err != nil && !errors.Is(err, flag.ErrHelp) {
			return failure(err)
		}
		return code
	default:
		usage()
		return 2
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: swabbie validate SCENARIO.json | swabbie run [flags] SCENARIO.json")
}

func failure(err error) int {
	fmt.Fprintln(os.Stderr, "swabbie:", err)
	return 2
}

func runCommand(ctx context.Context, args []string) (int, error) {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	driverName := flags.String("driver", os.Getenv("SWABBIE_DRIVER_MODEL"), "vision-capable driver model")
	judgeName := flags.String("judge", os.Getenv("SWABBIE_JUDGE_MODEL"), "vision-capable judge model")
	baseURL := flags.String("base-url", envDefault("SWABBIE_BASE_URL", "https://api.openai.com/v1"), "OpenAI-compatible API base URL")
	output := flags.String("out", "runs", "parent directory for run artifacts")
	root := flags.String("evidence-root", "", "host fixture directory for verify_files")
	timeout := flags.Duration("timeout", 15*time.Minute, "total run deadline")
	settle := flags.Duration("settle", 600*time.Millisecond, "wait after each desktop action")
	startDelay := flags.Duration("start-delay", 3*time.Second, "time to focus the fixture before first capture")
	if err := flags.Parse(args); err != nil {
		return 0, err
	}
	if flags.NArg() != 1 || *driverName == "" || *judgeName == "" {
		return 2, fmt.Errorf("run requires one scenario path and both driver and judge models (see swabbie run -h)")
	}
	if *timeout <= 0 || *settle < 0 || *startDelay < 0 {
		return 2, fmt.Errorf("timeout must be positive and delays cannot be negative")
	}
	base, err := url.Parse(*baseURL)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return 2, fmt.Errorf("base-url must be an HTTP(S) API base URL without credentials, query or fragment")
	}
	s, err := loadScenario(flags.Arg(0))
	if err != nil {
		return 2, err
	}
	var files *os.Root
	if *root != "" {
		files, err = os.OpenRoot(*root)
		if err != nil {
			return 2, err
		}
		defer files.Close()
	} else if len(s.VerifyFiles) != 0 {
		return 2, fmt.Errorf("-evidence-root is required for verify_files")
	}
	if err := os.MkdirAll(*output, 0700); err != nil {
		return 2, err
	}
	dir, err := os.MkdirTemp(*output, "run-")
	if err != nil {
		return 2, err
	}
	endpoint := strings.TrimRight(base.String(), "/") + "/chat/completions"
	key := envDefault("SWABBIE_API_KEY", os.Getenv("OPENAI_API_KEY"))
	client := &http.Client{
		Timeout: 2 * time.Minute,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	r := runner{
		driver: chatModel{client: client, endpoint: endpoint, key: key, name: *driverName},
		judge:  chatModel{client: client, endpoint: endpoint, key: key, name: *judgeName},
		dir:    dir, files: files, settle: *settle,
	}
	result := report{Scenario: s, DriverModel: *driverName, JudgeModel: *judgeName, Started: time.Now().UTC()}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	err = runDesktop(ctx, &r, &result, *startDelay)
	result.WallMS = time.Since(result.Started).Milliseconds()
	if err != nil {
		result.Status, result.Error = "error", err.Error()
	}
	path := filepath.Join(dir, "report.json")
	data, writeErr := json.MarshalIndent(result, "", "  ")
	if writeErr == nil {
		writeErr = os.WriteFile(path, append(data, '\n'), 0600)
	}
	if writeErr != nil {
		return 2, errors.Join(err, writeErr)
	}
	fmt.Printf("%s: %s\nReport: %s\n", s.ID, result.Status, path)
	if result.Assessment != nil {
		for _, c := range result.Assessment.Criteria {
			fmt.Printf("  %s: %s — %s\n", c.ID, c.Verdict, c.Reason)
		}
	}
	switch result.Status {
	case "pass":
		return 0, nil
	case "fail":
		return 1, nil
	case "inconclusive":
		return 3, nil
	default:
		return 2, err
	}
}

func runDesktop(ctx context.Context, r *runner, result *report, startDelay time.Duration) error {
	release, err := lockDesktop()
	if err != nil {
		return err
	}
	defer release()
	r.desktop, err = newDesktop(r.dir)
	if err != nil {
		return err
	}
	if startDelay > 0 {
		fmt.Fprintf(os.Stderr, "Focus the fixture on the main display; capture starts in %s.\n", startDelay)
		if err := pause(ctx, startDelay); err != nil {
			return err
		}
	}
	return r.run(ctx, result)
}

func envDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
