package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

type result struct {
	Line     int       `json:"line"`
	Chars    int       `json:"chars"`
	Findings []Finding `json:"findings"`
}

func run(in io.Reader, out io.Writer, o Options, asJSON bool) (errors, warns, total int) {
	var all []result
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	line := 0
	for sc.Scan() {
		line++
		msg := sc.Text()
		if msg == "" {
			continue
		}
		total++
		fs := Lint(msg, o)
		all = append(all, result{line, utf8.RuneCountInString(msg), fs})
		for _, f := range fs {
			if f.Severity == "error" {
				errors++
			} else {
				warns++
			}
			if !asJSON {
				fmt.Fprintf(out, "line %d  %-5s %-11s %s\n", line, f.Severity, f.Rule, f.Detail)
			}
		}
	}
	if asJSON {
		json.NewEncoder(out).Encode(all)
	} else {
		fmt.Fprintf(out, "%d message(s), %d error(s), %d warning(s)\n", total, errors, warns)
	}
	return
}

func main() {
	o := Options{}
	flag.IntVar(&o.Max, "max", 300, "maximum characters; set this to the limit your account has")
	flag.IntVar(&o.MaxEmoji, "max-emoji", 2, "maximum emoji")
	flag.IntVar(&o.MaxLinks, "max-links", 0, "maximum links")
	flag.IntVar(&o.MaxExclam, "max-exclamations", 1, "maximum exclamation marks")
	asJSON := flag.Bool("json", false, "print findings as JSON")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: linkedin-message-lint [flags] [file]   (one message per line; stdin when no file)")
		flag.PrintDefaults()
	}
	flag.Parse()
	in := io.Reader(os.Stdin)
	if flag.NArg() > 0 {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		defer f.Close()
		in = f
	}
	errs, _, _ := run(in, os.Stdout, o, *asJSON)
	if errs > 0 {
		os.Exit(1)
	}
}
