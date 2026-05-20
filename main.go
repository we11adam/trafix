package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"trafix/internal/qbt"
	"trafix/internal/trafix"
)

const (
	defaultHost = "http://localhost:8080"
	defaultUser = "admin"
	defaultPass = "adminadmin"
)

type stringFlag struct {
	value string
	set   bool
}

func (f *stringFlag) Set(value string) error {
	f.value = value
	f.set = true
	return nil
}

func (f *stringFlag) String() string {
	return f.value
}

func main() {
	language := trafix.DetectLanguage(os.Getenv)
	text := trafix.TextFor(language)

	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, text.ErrorPrefix, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	return runWithEnv(args, os.Getenv, os.Stdin, os.Stdout, os.Stderr)
}

func runWithEnv(args []string, getenv func(string) string, in io.Reader, out, errOut io.Writer) error {
	var oldValue stringFlag
	var newValue stringFlag
	language := trafix.DetectLanguage(getenv)
	text := trafix.TextFor(language)

	fs := flag.NewFlagSet("trafix", flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), text.UsageHeader)
		fs.PrintDefaults()
	}

	host := fs.String("host", envOrDefault(getenv, "QBIT_HOST", defaultHost), text.HostFlag)
	user := fs.String("user", envOrDefault(getenv, "QBIT_USER", defaultUser), text.UserFlag)
	pass := fs.String("pass", envOrDefault(getenv, "QBIT_PASS", defaultPass), text.PassFlag)
	execute := fs.Bool("execute", false, text.ExecuteFlag)
	useCache := fs.Bool("cache", false, text.CacheFlag)
	timeout := fs.Duration("timeout", 30*time.Second, text.TimeoutFlag)
	fs.Var(&oldValue, "old", text.OldFlag)
	fs.Var(&newValue, "new", text.NewFlag)

	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%s: %s", text.UnexpectedArgs, strings.Join(fs.Args(), " "))
	}
	if !oldValue.set {
		return errors.New(text.OldRequired)
	}
	if oldValue.value == "" {
		return errors.New(text.OldEmpty)
	}
	if !newValue.set {
		return errors.New(text.NewRequired)
	}

	client, err := qbt.NewClient(*host, *user, *pass, *timeout)
	if err != nil {
		return err
	}

	return trafix.Run(context.Background(), trafix.Options{
		Old:       oldValue.value,
		New:       newValue.value,
		Execute:   *execute,
		UseCache:  *useCache,
		CachePath: trafix.DefaultCachePath(getenv),
		Language:  language,
		In:        in,
		Out:       out,
	}, trafix.NewQBTAdapter(client))
}

func envOrDefault(getenv func(string) string, name, fallback string) string {
	if value := getenv(name); value != "" {
		return value
	}
	return fallback
}
