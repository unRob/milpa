#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>
@milpa.load_util user-input

MILPA_REPOS_USER="${XDG_DATA_HOME:-$HOME}/.local/share/milpa/clones"
MILPA_REPOS_GLOBAL="${MILPA_ROOT}/repos"

@milpa.log info "Removing $(@milpa.fmt bold "$MILPA_ARG_PATH")"
if [[ -L "$MILPA_ARG_PATH" ]]; then
  src="$(dirname "$(readlink "$MILPA_ARG_PATH")")"
  if [[ $src = "${MILPA_REPOS_GLOBAL}/"* ]] || [[ $src = "${MILPA_REPOS_USER}/"* ]]; then
    @milpa.log info "removing cloned source at $src"
    rm -rf "$src"
  fi
  rm -f "$MILPA_ARG_PATH"
else
  rm -rf "$MILPA_ARG_PATH"
fi

if [[ -f "$MILPA_ARG_PATH/hooks/post-uninstall.sh" ]]; then
  @milpa.log warn "Post-install hook found"

  @milpa.log info "Running post-uninstall hook"
  if @milpa.confirm "Continue?"; then
    @milpa.log warn "Running post-uninstall hook at $(pwd)/hooks/post-uninstall.sh"
    #shellcheck disable=SC1091
    MILPA_REPO="" bash "hooks/post-uninstall.sh" || @milpa.log error "post-uninstall hook failed for $1"
  else
    @milpa.log info "post-upgrade hook skipped"
  fi
fi

@milpa.log complete "$MILPA_ARG_PATH uninstalled"
