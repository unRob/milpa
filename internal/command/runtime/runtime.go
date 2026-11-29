// SPDX-License-Identifier: Apache-2.0
// Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
package runtime

import (
	"fmt"
	"os"
	"strconv"

	"git.rob.mx/nidito/chinampa/pkg/command"
	"git.rob.mx/nidito/chinampa/pkg/logger"
	"github.com/unrob/milpa/internal/command/kind"
	"github.com/unrob/milpa/internal/command/meta"
	_c "github.com/unrob/milpa/internal/constants"
	"github.com/unrob/milpa/internal/errors"
)

var log = logger.Sub("runtime")

// CanRun is the last runtime check before actually calling a command.
func CanRun(cmd *command.Command) error {
	if cmd.Meta == nil {
		return errors.ProgrammerError{
			Err: fmt.Errorf("unknown meta for command: %s", cmd.FullName()),
		}
	}

	m, ok := cmd.Meta.(meta.Meta)
	if !ok {
		return errors.ProgrammerError{
			Err: fmt.Errorf("unknown meta type for command %s: %T", cmd.FullName(), cmd.Meta),
		}
	}

	return m.Error
}

// Run is the chinampa action to be take on a valid command.
func Run(cmd *command.Command) error {
	m := cmd.Meta.(meta.Meta)
	if err := CanRun(cmd); err != nil {
		return err
	}
	// logger.Main.Debugf("running command")
	switch m.Kind {
	case kind.Executable:
		return Executable(cmd)
	case kind.ShellScript, kind.Source:
		return Shell(cmd)
	}

	return fmt.Errorf("no runtime available for milpa command %s with kind %s", cmd.FullName(), m.Kind)
}

// Shell replaces the current process with a shell invocation for a command.
func Shell(cmd *command.Command) error {
	env := ToEval(cmd)

	if fd := os.Getenv(_c.EnvVarCompaOut); fd != "" {
		i, err := strconv.ParseUint(fd, 10, 64)
		if err == nil {
			_, err := os.NewFile(uintptr(i), "compa-out").WriteString(env)
			return err
		}
	}

	fmt.Println(env)
	return nil
}

// Executable replaces the current process with the forked command.
func Executable(cmd *command.Command) error {
	env := ToEval(cmd)

	if fd := os.Getenv(_c.EnvVarCompaOut); fd != "" {
		i, err := strconv.ParseUint(fd, 10, 64)
		if err == nil {
			_, err := os.NewFile(uintptr(i), "compa-out").WriteString(env)
			return err
		}
	}

	fmt.Println(env)
	return nil
}
