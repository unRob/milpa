// SPDX-License-Identifier: Apache-2.0
// Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
package runtime

import (
	"os"
	"strconv"
	"strings"

	"al.essio.dev/pkg/shellescape"
	"git.rob.mx/nidito/chinampa/pkg/command"
	"git.rob.mx/nidito/chinampa/pkg/env"
	"git.rob.mx/nidito/chinampa/pkg/runtime"
	"github.com/spf13/pflag"
	"github.com/unrob/milpa/internal/command/meta"
	_c "github.com/unrob/milpa/internal/constants"
	"github.com/unrob/milpa/internal/repo"
	"github.com/unrob/milpa/internal/util"
)

func rootEnv() map[string]string {
	res := map[string]string{
		_c.EnvVarMilpaRoot:       repo.Root,
		_c.EnvVarMilpaPath:       strings.Join(repo.Path, ":"),
		_c.EnvVarMilpaPathParsed: "true",
	}
	trueString := strconv.FormatBool(true)

	if !runtime.ColorEnabled() {
		res[env.NoColor] = trueString
	} else if util.IsTrueIsh(os.Getenv(env.ForceColor)) {
		res[env.ForceColor] = "always"
	}

	if runtime.DebugEnabled() {
		res[env.Debug] = trueString
	}

	if runtime.VerboseEnabled() {
		res[env.Verbose] = trueString
	} else if util.IsTrueIsh(os.Getenv(env.Silent)) {
		res[env.Silent] = trueString
	}

	return res
}

// ToEnv writes shell variables to dst.
func ArgumentsToEnv(cmd *command.Command, dst *[]string) []string {
	all := []string{}
	for _, arg := range cmd.Arguments {
		envVarName := envVarName(arg.EnvName(), _c.OutputPrefixArg)
		value := envVarPair(*envVarName, arg)
		*dst = append(*dst, *value)

		if arg.Repeats() {
			vals := arg.ToValue().([]string)
			all = append(all, vals...)
		} else {
			all = append(all, arg.ToString())
		}
	}
	return all
}

// FlagNames are flags also available as environment variables.
var flagNames = map[string]string{
	"no-color":        env.NoColor,
	"color":           env.ForceColor,
	"silent":          env.Silent,
	"verbose":         env.Verbose,
	"skip-validation": env.ValidationDisabled,
}

// ToEnv writes shell variables to dst.
func OptionsToEnv(cmd *command.Command, dst *[]string) {
	cmd.FlagSet().VisitAll(func(f *pflag.Flag) {
		name := f.Name
		if name == _c.HelpCommandName {
			return
		}
		envVar := envVarName(name, _c.OutputPrefixOpt)

		// check if part of global flags
		if _, ok := flagNames[name]; ok {
			value := f.Value.String()
			if value == "false" {
				return
			}
			*dst = append(*dst, *envVarValue(*envVar, value))
			return
		}

		if opt := cmd.Options[name]; opt != nil {
			if f.Value.Type() == "bool" && opt.ToString() == "false" {
				return
			}

			value := envVarPair(*envVar, opt)
			*dst = append(*dst, *value)
		}
	})
}

func EnvironmentMap(cmd *command.Command) map[string]string {
	meta := cmd.Meta.(meta.Meta)
	return map[string]string{
		_c.OutputCommandName: cmd.FullName(),
		_c.OutputCommandKind: string(meta.Kind),
		_c.OutputCommandRepo: meta.Repo,
		_c.OutputCommandPath: meta.Path,
	}
}

// ToEval returns a sequence of commands to be interpreted by a shell.
func ToEval(cmd *command.Command) string {
	output := []string{} // nolint:prealloc
	for name, value := range rootEnv() {
		output = append(output, *envVarValue(name, value))
	}

	for name, value := range EnvironmentMap(cmd) {
		output = append(output, *envVarValue(name, value))
	}

	OptionsToEnv(cmd, &output)
	args := ArgumentsToEnv(cmd, &output)

	for idx, arg := range args {
		args[idx] = shellescape.Quote(arg)
	}
	output = append(output, "set -- "+strings.Join(args, " "))

	res := strings.Join(output, "\n")
	return res
}
