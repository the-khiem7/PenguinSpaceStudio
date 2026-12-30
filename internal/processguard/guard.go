// Package processguard reports which running processes use a developer cache.
//
// It reads only process image names. It never opens, signals, or stops a
// process; a cache provider decides whether a match blocks cleanup or only
// warns about it.
package processguard

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// Lister returns the image names of the processes running now, such as
// "uvx.exe". Names may repeat, one entry per process.
type Lister interface {
	ProcessNames(ctx context.Context) ([]string, error)
}

// Rule names the processes that use a cache and whether a match blocks cleanup.
type Rule struct {
	// Images are compared case-insensitively, with or without ".exe".
	Images []string
	Block  bool
	Reason string
}

// Match is one image name that matched a rule, with how many processes run it.
type Match struct {
	Image string `json:"image"`
	Count int    `json:"count"`
}

// State is the in-use verdict for one cache at one moment.
type State struct {
	Checked  bool     `json:"checked"`
	Blocked  bool     `json:"blocked"`
	Warning  bool     `json:"warning"`
	Matches  []Match  `json:"matches"`
	Messages []string `json:"messages"`
}

// Evaluate applies rules to a process list. A listing error yields an
// unchecked, blocked state when any rule could block, because an unknown
// process list must not be read as "nothing is running".
func Evaluate(ctx context.Context, lister Lister, rules []Rule) State {
	state := State{Matches: []Match{}, Messages: []string{}}
	if len(rules) == 0 {
		state.Checked = true
		return state
	}
	names, err := lister.ProcessNames(ctx)
	if err != nil {
		for _, rule := range rules {
			if rule.Block {
				state.Blocked = true
			}
		}
		state.Warning = !state.Blocked
		state.Messages = append(state.Messages, fmt.Sprintf("Could not read the running process list (%v), so in-use state is unknown.", err))
		return state
	}
	state.Checked = true
	counts := map[string]int{}
	for _, name := range names {
		counts[normalize(name)]++
	}
	seen := map[string]bool{}
	for _, rule := range rules {
		matched := []string{}
		for _, image := range rule.Images {
			key := normalize(image)
			if counts[key] == 0 {
				continue
			}
			matched = append(matched, fmt.Sprintf("%s x%d", key+".exe", counts[key]))
			if !seen[key] {
				seen[key] = true
				state.Matches = append(state.Matches, Match{Image: key + ".exe", Count: counts[key]})
			}
		}
		if len(matched) == 0 {
			continue
		}
		if rule.Block {
			state.Blocked = true
		} else {
			state.Warning = true
		}
		state.Messages = append(state.Messages, fmt.Sprintf("%s Running: %s.", rule.Reason, strings.Join(matched, ", ")))
	}
	sort.Slice(state.Matches, func(i, j int) bool { return state.Matches[i].Image < state.Matches[j].Image })
	return state
}

func normalize(image string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(image)), ".exe")
}

// StaticLister returns a fixed list; tests and fixtures use it.
type StaticLister []string

func (s StaticLister) ProcessNames(context.Context) ([]string, error) {
	return append([]string(nil), s...), nil
}
