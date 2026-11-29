// SPDX-License-Identifier: Apache-2.0
// Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
package runtime

import (
	"fmt"
	"strings"

	"al.essio.dev/pkg/shellescape"
	_c "github.com/unrob/milpa/internal/constants"
)

type valueSource interface {
	ToValue() any
	ToString() string
	Repeats() bool
}

func envVarValue(envName, value string) *string {
	value = shellescape.Quote(value)
	value = fmt.Sprintf("export %s=%s", envName, value)
	return &value
}

func envVarName(name string, prefix string) *string {
	if name == _c.HelpCommandName {
		return nil
	}
	if envName, ok := flagNames[name]; ok {
		return &envName
	}
	envName := fmt.Sprintf("%s%s", prefix, strings.ToUpper(strings.ReplaceAll(name, "-", "_")))
	return &envName
}

func envVarPair(name string, src valueSource) *string {
	if src.Repeats() {
		temp := []string{} // nolint:prealloc
		var value string
		for _, v := range src.ToValue().([]string) {
			v = shellescape.Quote(v)
			temp = append(temp, v)
		}
		value = fmt.Sprintf("declare -a %s=( %s )", name, strings.Join(temp, " "))
		return &value
	}

	value := src.ToString()
	return envVarValue(name, value)
}
