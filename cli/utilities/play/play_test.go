package main

import (
	"slices"
	"testing"

	"wilderzone.org/tai/internal/config"
)

func TestUnrecognisedArgumentsAreIgnored(t *testing.T) {
	// A shortcut written for a newer launcher may pass flags this one doesn't know, which
	// mustn't stop the game from starting, nor hide the flags it does know.
	for _, test := range []struct {
		name string
		command []string
		loginServer string
		prepare bool
		ignored []string
	}{
		{"no arguments", []string{}, config.DEFAULT_LOGIN_SERVER, false, []string{}},
		{"only known flags", []string{"-hostx=ta.example.com", "-prepare"}, "ta.example.com", true, []string{}},
		{"two dashes", []string{"--hostx=ta.example.com"}, "ta.example.com", false, []string{}},
		{"unknown flag with its value", []string{"-hostx=ta.example.com", "-appid=Example"}, "ta.example.com", false, []string{"-appid=Example"}},
		{"unknown flag before a known one", []string{"-new", "-prepare"}, config.DEFAULT_LOGIN_SERVER, true, []string{"-new"}},
		{"unknown flag's value given separately", []string{"-appid", "Example", "-hostx=ta.example.com"}, "ta.example.com", false, []string{"-appid", "Example"}},
		{"known flag's value given separately", []string{"-hostx", "ta.example.com", "-new"}, "ta.example.com", false, []string{"-new"}},
		{"known flag's value that looks like a flag", []string{"-hostx", "-new"}, "-new", false, []string{}},
		{"help flags", []string{"-h", "-help", "-prepare"}, config.DEFAULT_LOGIN_SERVER, true, []string{"-h", "-help"}},
		{"stray argument", []string{"stray", "-hostx=ta.example.com"}, "ta.example.com", false, []string{"stray"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			args, ignored, err := parseArguments(test.command)
			if err != nil {
				t.Fatalf("parse %q: %v", test.command, err)
			}
			if args.loginServer != test.loginServer || args.prepare != test.prepare {
				t.Errorf("got loginServer=%q, prepare=%t; want loginServer=%q, prepare=%t", args.loginServer, args.prepare, test.loginServer, test.prepare)
			}
			if !slices.Equal(ignored, test.ignored) {
				t.Errorf("ignored %q, want %q", ignored, test.ignored)
			}
		})
	}
}

func TestKnownFlagsWithBadValuesAreStillErrors(t *testing.T) {
	// Ignoring these would start the game with something other than what was asked for.
	for _, command := range [][]string{
		{"-hostx"},
		{"-prepare=maybe"},
	} {
		if _, _, err := parseArguments(command); err == nil {
			t.Errorf("parse %q: got no error", command)
		}
	}
}
