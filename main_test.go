package main

import (
	"errors"
	"flag"
	"io"
	"strings"
	"testing"
)

func TestRunRequiresOldAndNewFlags(t *testing.T) {
	err := runWithEnv([]string{"--old", "old.example"}, testEnv("LANG", "en_US.UTF-8"), strings.NewReader(""), io.Discard, io.Discard)
	if err == nil {
		t.Fatal("expected missing --new error")
	}
	if !strings.Contains(err.Error(), "--new is required") {
		t.Fatalf("unexpected error: %v", err)
	}

	err = runWithEnv([]string{"--new", "new.example"}, testEnv("LANG", "en_US.UTF-8"), strings.NewReader(""), io.Discard, io.Discard)
	if err == nil {
		t.Fatal("expected missing --old error")
	}
	if !strings.Contains(err.Error(), "--old is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunDoesNotRegisterHaystackNeedleFlags(t *testing.T) {
	err := runWithEnv([]string{"--haystack", "old.example", "--needle", "new.example"}, testEnv("LANG", "en_US.UTF-8"), strings.NewReader(""), io.Discard, io.Discard)
	if err == nil {
		t.Fatal("expected unknown flag error")
	}
	if !strings.Contains(err.Error(), "flag provided but not defined: -haystack") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunWithChineseLocalePrintsChineseHelp(t *testing.T) {
	var errOut strings.Builder
	err := runWithEnv([]string{"--help"}, testEnv("LANG", "zh_CN.UTF-8"), strings.NewReader(""), io.Discard, &errOut)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected help error, got %v", err)
	}

	output := errOut.String()
	if !strings.Contains(output, "用法: trafix [选项]") {
		t.Fatalf("help output missing Chinese usage: %s", output)
	}
	if !strings.Contains(output, "要替换的旧 Tracker URL 片段") {
		t.Fatalf("help output missing Chinese old flag text: %s", output)
	}
}

func testEnv(values ...string) func(string) string {
	env := make(map[string]string, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		env[values[i]] = values[i+1]
	}
	return func(name string) string {
		return env[name]
	}
}
