// Package providertest holds test doubles shared by provider tests.
package providertest

import (
	"context"
	"errors"
	"strings"
)

// FakeRunner is a test double that answers commands by their joined
// arguments. It is exported for provider tests in sibling packages.
type FakeRunner struct {
	Executable string
	LookErr    error
	Responses  map[string]func() (string, error)
	Calls      []string
}

func (r *FakeRunner) LookPath(string) (string, error) {
	if r.LookErr != nil {
		return "", r.LookErr
	}
	return r.Executable, nil
}

func (r *FakeRunner) Run(_ context.Context, _ string, arguments ...string) (string, error) {
	key := strings.Join(arguments, " ")
	r.Calls = append(r.Calls, key)
	if respond, ok := r.Responses[key]; ok {
		return respond()
	}
	return "", errors.New("unexpected command: " + key)
}
