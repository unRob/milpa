// SPDX-License-Identifier: Apache-2.0
// Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
package actions_test

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

	"git.rob.mx/nidito/chinampa"
	"git.rob.mx/nidito/chinampa/pkg/command"
	"github.com/spf13/cobra"
	. "github.com/unrob/milpa/internal/actions"
	"github.com/unrob/milpa/internal/command/meta"
	_c "github.com/unrob/milpa/internal/constants"
	"github.com/unrob/milpa/internal/errors"
	"github.com/unrob/milpa/internal/repo"
)

// the chinampa registry caches its sorted command list on first read, so every
// command doctor should see is registered once, before any test runs.
func init() {
	chinampa.Register(
		&command.Command{
			Path:        []string{"doctortest", "good"},
			Summary:     "a valid command",
			Description: "a valid command with meta",
			Meta:        meta.Meta{Path: "/repo/.milpa/commands/doctortest/good.sh"},
		},
		&command.Command{
			Path:        []string{"doctortest", "hidden"},
			Summary:     "hidden",
			Description: "hidden commands are skipped",
			Hidden:      true,
		},
		&command.Command{
			Path: []string{"doctortest", "invalid"},
			Meta: meta.Meta{Path: "/repo/.milpa/commands/doctortest/invalid.sh"},
		},
		&command.Command{
			Path:        []string{"doctortest", "spec-error"},
			Summary:     "spec error",
			Description: "a command whose spec failed to parse",
			Meta: meta.Meta{
				Path: "/repo/.milpa/commands/doctortest/spec-error.sh",
				Error: errors.SpecError{
					Err:         fmt.Errorf("yaml: bad indentation"),
					Path:        "/repo/.milpa/commands/doctortest/spec-error.yaml",
					CommandName: "doctortest spec-error",
				},
			},
		},
	)
}

func runDoctor(t *testing.T, summary bool) (string, error) {
	t.Helper()
	out := bytes.Buffer{}
	cmd := &cobra.Command{Use: "doctor"}
	cmd.Flags().Bool("summary", false, "")
	if summary {
		if err := cmd.Flags().Set("summary", "true"); err != nil {
			t.Fatalf("could not set flag: %s", err)
		}
	}
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	Doctor.SetBindings()
	Doctor.Cobra = cmd

	err := Doctor.Run(cmd, []string{})
	return out.String(), err
}

func TestDoctorModeEnabled(t *testing.T) {
	original := os.Args
	defer func() { os.Args = original }()

	cases := map[string]struct {
		args     []string
		expected bool
	}{
		"too short":   {[]string{"milpa", "itself"}, false},
		"doctor":      {[]string{"milpa", "itself", "doctor"}, true},
		"other":       {[]string{"milpa", "itself", "docs"}, false},
		"not itself":  {[]string{"milpa", "help", "doctor"}, false},
		"with suffix": {[]string{"milpa", "itself", "doctor", "--summary"}, true},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			os.Args = c.args
			if got := DoctorModeEnabled(); got != c.expected {
				t.Fatalf("expected %v for %v, got %v", c.expected, c.args, got)
			}
		})
	}
}

func TestDoctorReportsFailures(t *testing.T) {
	repo.Root = "/repo/a:/repo/b"
	repo.Path = []string{"/repo/a/.milpa", "/repo/b/.milpa"}
	t.Setenv(_c.EnvVarMilpaPath, strings.Join(repo.Path, ":"))
	defer func() {
		repo.Root = ""
		repo.Path = []string{}
	}()

	out, err := runDoctor(t, false)
	if err == nil {
		t.Fatalf("expected doctor to fail, got output:\n%s", out)
	}

	if _, ok := err.(errors.ProgrammerError); !ok {
		t.Fatalf("expected a ProgrammerError, got %T: %s", err, err)
	}

	for _, expected := range []string{
		"doctortest invalid - 2 issues",
		"doctortest spec-error - 1 issue",
	} {
		if !strings.Contains(err.Error(), expected) {
			t.Errorf("expected error to contain %q, got:\n%s", expected, err)
		}
	}
	if strings.Contains(err.Error(), "doctortest good") {
		t.Errorf("valid command reported as failing:\n%s", err)
	}

	for _, expected := range []string{
		_c.EnvVarMilpaRoot + " is: /repo/a\n/repo/b",
		_c.EnvVarMilpaPath + " is: \n/repo/a/.milpa\n/repo/b/.milpa",
		"Runnable commands:",
		"could not validate spec at /repo/.milpa/commands/doctortest/spec-error.yaml: yaml: bad indentation",
		"Summary",
		"-----------",
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("expected output to contain %q, got:\n%s", expected, out)
		}
	}

	if strings.Contains(out, "hidden commands are skipped") {
		t.Errorf("hidden command was validated:\n%s", out)
	}
}

func TestDoctorSummary(t *testing.T) {
	repo.Root = ""
	repo.Path = []string{}
	t.Setenv(_c.EnvVarMilpaPath, "")

	out, err := runDoctor(t, true)
	if err == nil {
		t.Fatalf("expected doctor to fail, got output:\n%s", out)
	}

	for _, expected := range []string{
		_c.EnvVarMilpaRoot + " is: empty",
		_c.EnvVarMilpaPath + " is: empty",
	} {
		if !strings.Contains(out, expected) {
			t.Errorf("expected output to contain %q, got:\n%s", expected, out)
		}
	}

	// only failing commands get a separator in summary mode
	if count := strings.Count(out, "-----------"); count != 2 {
		t.Errorf("expected 2 separators in summary mode, found %d:\n%s", count, out)
	}
}
