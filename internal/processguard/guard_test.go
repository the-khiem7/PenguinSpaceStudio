package processguard

import (
	"context"
	"errors"
	"testing"
)

var uvRules = []Rule{{Images: []string{"uv", "uvx"}, Block: true, Reason: "uv cache holds environments of running uv/uvx processes."}}

func TestEvaluateBlocksWhenUvxRuns(t *testing.T) {
	state := Evaluate(context.Background(), StaticLister{"explorer.exe", "UVX.EXE", "uvx.exe", "uv.exe"}, uvRules)
	if !state.Checked || !state.Blocked || state.Warning {
		t.Fatalf("expected checked blocked state, got %+v", state)
	}
	if len(state.Matches) != 2 || state.Matches[0] != (Match{Image: "uv.exe", Count: 1}) || state.Matches[1] != (Match{Image: "uvx.exe", Count: 2}) {
		t.Fatalf("unexpected matches %+v", state.Matches)
	}
}

func TestEvaluateClearWhenNothingMatches(t *testing.T) {
	state := Evaluate(context.Background(), StaticLister{"explorer.exe", "uvicorn.exe"}, uvRules)
	if !state.Checked || state.Blocked || state.Warning || len(state.Matches) != 0 {
		t.Fatalf("expected clear state, got %+v", state)
	}
}

func TestEvaluateWarnOnlyRule(t *testing.T) {
	state := Evaluate(context.Background(), StaticLister{"gopls.exe"}, []Rule{{Images: []string{"gopls"}, Reason: "An editor language server reads the module cache."}})
	if state.Blocked || !state.Warning || len(state.Messages) != 1 {
		t.Fatalf("expected warning, got %+v", state)
	}
}

type failingLister struct{}

func (failingLister) ProcessNames(context.Context) ([]string, error) {
	return nil, errors.New("denied")
}

func TestEvaluateListingFailureBlocksBlockingRules(t *testing.T) {
	state := Evaluate(context.Background(), failingLister{}, uvRules)
	if state.Checked || !state.Blocked {
		t.Fatalf("unknown process list must block, got %+v", state)
	}
	warnOnly := Evaluate(context.Background(), failingLister{}, []Rule{{Images: []string{"gopls"}}})
	if warnOnly.Blocked || !warnOnly.Warning {
		t.Fatalf("unknown process list must warn for warn-only rules, got %+v", warnOnly)
	}
}

func TestEvaluateNoRulesIsClear(t *testing.T) {
	state := Evaluate(context.Background(), failingLister{}, nil)
	if !state.Checked || state.Blocked || state.Warning {
		t.Fatalf("no rules must be clear, got %+v", state)
	}
}
