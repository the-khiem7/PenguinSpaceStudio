package nuget

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/the-khiem7/PenguinSpaceStudio/internal/core"
	"github.com/the-khiem7/PenguinSpaceStudio/internal/providers/providertest"
)

func TestNuGetLocalsKindsClearOnlyTheirOwnFolder(t *testing.T) {
	for providerID, l := range locals {
		t.Run(l.kind, func(t *testing.T) {
			base := t.TempDir()
			root := filepath.Join(base, l.kind)
			other := filepath.Join(base, "other-kind", "keep.nupkg")
			write(t, filepath.Join(root, "x.bin"), 1500)
			write(t, other, 700)
			runner := &providertest.FakeRunner{Executable: filepath.Join(base, "dotnet.exe"), Responses: map[string]func() (string, error){
				"--version": func() (string, error) { return "10.0.103", nil },
				"nuget locals " + l.kind + " --list --force-english-output": func() (string, error) {
					return l.kind + ": " + root + string(filepath.Separator) + "\n", nil
				},
				"nuget locals " + l.kind + " --clear --force-english-output": func() (string, error) {
					return "Clearing NuGet " + l.kind, os.RemoveAll(filepath.Join(root, "x.bin"))
				},
			}}
			provider := NewLocalsProvider(providerID, runner)
			inspection, err := core.InspectProvider(context.Background(), provider)
			if err != nil {
				t.Fatal(err)
			}
			action := inspection.Plan.Actions[0]
			if action.Observed.Bytes != 1500 || action.Risk != l.risk || action.RecoveryCost != l.recovery {
				t.Fatalf("unexpected action %+v", action)
			}
			if _, err := provider.Execute(context.Background(), inspection.Plan, true); err != nil {
				t.Fatal(err)
			}
			verification, err := provider.Verify(context.Background(), inspection.Plan)
			if err != nil || verification.ReclaimedActual.Bytes != 1500 {
				t.Fatalf("unexpected verification %+v %v", verification, err)
			}
			if _, err := os.Stat(other); err != nil {
				t.Fatal("another NuGet folder must survive")
			}
		})
	}
	if locals[GlobalPackagesProviderID].risk != core.RiskReview {
		t.Fatal("global packages must be Review")
	}
}

func write(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}
