// Command evidence builds and checks per-issue evidence docs.
//
//	go test -json ./... | evidence report -issue 4 -md out.md -html out.html -cmd "go test -race ./..." -commit abc1234
//	curl -si localhost:8080/v1/dashboard | evidence term -title "curl" -cmd "curl -si localhost:8080/v1/dashboard" -html out.html
//	PR_BODY="Closes #4" evidence check -root .
//
// report and term print the page size as WIDTHxHEIGHT for scripts/evidence/shoot.sh.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/navirevenge/finance-widget/tools/evidence/internal/gate"
	"github.com/navirevenge/finance-widget/tools/evidence/internal/gotest"
	"github.com/navirevenge/finance-widget/tools/evidence/internal/term"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "report":
		err = report(os.Args[2:])
	case "term":
		err = termCmd(os.Args[2:])
	case "check":
		err = check(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "evidence:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: evidence report|term|check [flags]")
	os.Exit(2)
}

func report(args []string) error {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	issue := fs.Int("issue", 0, "issue number (selects TestAcceptanceIssue<N>)")
	md := fs.String("md", "", "write the markdown table here")
	htmlOut := fs.String("html", "", "write the terminal page here")
	command := fs.String("cmd", "go test ./...", "the command that produced the input, shown in both outputs")
	commit := fs.String("commit", "", "commit the run was made on")
	_ = fs.Parse(args)
	if *issue == 0 {
		return fmt.Errorf("-issue is required")
	}
	rep, err := gotest.Parse(os.Stdin, *issue)
	if err != nil {
		return err
	}
	if *md != "" {
		if err := os.WriteFile(*md, []byte(rep.Markdown(*command, *commit)), 0o644); err != nil {
			return err
		}
	}
	if *htmlOut != "" {
		p := term.Render(fmt.Sprintf("Acceptance tests · issue #%d", *issue), *command+" -run TestAcceptanceIssue"+fmt.Sprint(*issue)+" -v", rep.TerminalLines())
		if err := os.WriteFile(*htmlOut, []byte(p.HTML), 0o644); err != nil {
			return err
		}
		fmt.Printf("%dx%d\n", p.Width, p.Height)
	}
	if !rep.AllPassed() {
		return fmt.Errorf("issue #%d: not every acceptance test passed", *issue)
	}
	return nil
}

func termCmd(args []string) error {
	fs := flag.NewFlagSet("term", flag.ExitOnError)
	title := fs.String("title", "Terminal", "window title")
	command := fs.String("cmd", "", "command shown after the prompt")
	htmlOut := fs.String("html", "", "write the page here (required)")
	_ = fs.Parse(args)
	if *htmlOut == "" {
		return fmt.Errorf("-html is required")
	}
	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return err
	}
	p := term.Render(*title, *command, lines)
	if err := os.WriteFile(*htmlOut, []byte(p.HTML), 0o644); err != nil {
		return err
	}
	fmt.Printf("%dx%d\n", p.Width, p.Height)
	return nil
}

// check reads the PR description from $PR_BODY (never from a shell-expanded
// argument, so PR text can't inject commands into the CI shell).
func check(args []string) error {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	root := fs.String("root", ".", "repository root")
	_ = fs.Parse(args)
	closes, problems := gate.Check(*root, os.Getenv("PR_BODY"))
	if len(closes) == 0 {
		fmt.Println("This PR closes no issue, so no evidence doc is required.")
		return nil
	}
	refs := make([]string, len(closes))
	for i, n := range closes {
		refs[i] = fmt.Sprintf("#%d (%s)", n, gate.DocPath(n))
	}
	fmt.Println("Closes", strings.Join(refs, ", "))
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Printf("::error::%s\n", p)
		}
		return fmt.Errorf("%d evidence problem(s)", len(problems))
	}
	fmt.Println("✅ Evidence docs complete.")
	return nil
}
