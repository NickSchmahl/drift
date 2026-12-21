package story

import (
	"regexp"
	"sort"
	"strings"
)

// Command is one command line the player ran in the shell of the on-board console, as the shell
// reports it after each prompt.
type Command struct {
	Line string `json:"command"`
	Exit int    `json:"exit"`
	Cwd  string `json:"cwd,omitempty"`
	// Config holds the OpenTofu files of the directory tofu ran in (path relative to it, content),
	// sent by the shell after tofu commands. See package coderead.
	Config map[string]string `json:"config,omitempty"`
}

// Fact names. The story only reasons about these, never about raw text.
const (
	factDeviceOpened  = "device_opened"
	factLogbookOpened = "logbook_opened"
	factReadHandover  = "read_handover"
	factTofuInitOK    = "tofu_init_ok"
	factTofuPlanOK    = "tofu_plan_ok"
	factTofuFailed    = "tofu_failed"
	factTofuApplyOK   = "tofu_apply_ok"
	factGitCommitOK   = "git_commit_ok"
	factShowerStart   = "shower_start"
	factShowerEnd     = "shower_end"
	factSleep         = "sleep"
	factMorning       = "morning"
	factTofuStateOK   = "tofu_state_ok"
	factAdopted       = "adopted"
)

// signalNextChapter is not a fact: it asks the engine to start the next chapter.
const signalNextChapter = "next_chapter"

// clientSignals are the facts only the game client can see.
var clientSignals = map[string]bool{factDeviceOpened: true, factLogbookOpened: true}

// segmentSplit separates the parts of a command line: a && b, a; b, a | b.
var segmentSplit = regexp.MustCompile(`&&|\|\||;|\|`)

var hyphenTypeRe = regexp.MustCompile(`(?m)^\s*(?:resource|data)\s+"([A-Za-z0-9]+-[A-Za-z0-9_-]*)"`)

// hyphenType finds a resource or data type with a hyphen in the config, e.g. "station-shield".
func hyphenType(config map[string]string) string {
	names := make([]string, 0, len(config))
	for name := range config {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if m := hyphenTypeRe.FindStringSubmatch(config[name]); m != nil {
			return m[1]
		}
	}
	return ""
}

// runsTofu reports whether a part of the command line calls tofu, e.g. `cd x && tofu apply`.
func runsTofu(line string) bool {
	for _, seg := range segmentSplit.Split(line, -1) {
		if args := strings.Fields(seg); len(args) > 0 && args[0] == "tofu" {
			return true
		}
	}
	return false
}

// commandFacts turns a command line into facts. A failed line only counts its failures:
// with `a && b` we cannot tell which part failed, so nothing in it counts as success.
func commandFacts(c Command) []string {
	var facts []string
	for _, seg := range segmentSplit.Split(c.Line, -1) {
		args := strings.Fields(seg)
		if len(args) == 0 {
			continue
		}
		if c.Exit == 0 && mentionsHandover(args) {
			facts = append(facts, factReadHandover)
		}
		switch args[0] {
		case "tofu":
			facts = append(facts, tofuFacts(subcommand(args[1:]), c.Exit)...)
		case "git":
			if subcommand(args[1:]) == "commit" && c.Exit == 0 {
				facts = append(facts, factGitCommitOK)
			}
		}
	}
	return facts
}

func tofuFacts(sub string, exit int) []string {
	if exit != 0 {
		if sub == "plan" || sub == "apply" || sub == "import" {
			return []string{factTofuFailed}
		}
		return nil
	}
	switch sub {
	case "init":
		return []string{factTofuInitOK}
	case "plan":
		return []string{factTofuPlanOK}
	case "apply":
		return []string{factTofuApplyOK}
	case "state":
		return []string{factTofuStateOK}
	}
	return nil
}

// subcommand is the first argument that is not a flag, e.g. "plan" in `tofu -chdir=x plan`.
func subcommand(args []string) string {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			return a
		}
	}
	return ""
}

// readers are the commands that show a file's content.
var readers = map[string]bool{"cat": true, "less": true, "more": true, "head": true, "tail": true,
	"vim": true, "vi": true, "view": true, "nano": true, "bat": true}

func mentionsHandover(args []string) bool {
	if !readers[args[0]] {
		return false
	}
	for _, a := range args[1:] {
		if strings.Contains(strings.ToUpper(a), "UEBERGABE") {
			return true
		}
	}
	return false
}
