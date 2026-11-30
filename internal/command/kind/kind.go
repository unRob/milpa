// SPDX-License-Identifier: Apache-2.0
// Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
package kind

type Kind string

const (
	Unknown     Kind = ""
	Executable  Kind = "executable"
	Source      Kind = "source"
	Virtual     Kind = "virtual"
	Root        Kind = "root"
	ShellScript Kind = "shell-script"
)

type Shell string

const (
	ShellUnknown Shell = ""
	ShellBash    Shell = "bash"
)
