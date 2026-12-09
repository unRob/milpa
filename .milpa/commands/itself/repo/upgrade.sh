#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>

@milpa.load_util user-input

function upgrade_repo() {
  @milpa.log info "Upgrading $(@milpa.fmt bold "$1")"

  cd "$1" || @milpa.fail "could not cd into $1"
  git pull --depth=1 origin "$(git branch --show-current)" || @milpa.fail "Could not upgrade $1"
  @milpa.log "${2:-complete}" "Upgraded $1"

  if [[ -f "hooks/post-upgrade.sh" ]]; then
    @milpa.log warn "post-upgrade hook found"
    if @milpa.confirm "Continue?"; then
      @milpa.log warn "Running post-upgrade hook at $(pwd)/hooks/post-upgrade.sh"
      #shellcheck disable=SC1091
      MILPA_REPO="$1" bash "hooks/post-upgrade.sh" || @milpa.log error "post-upgrade hook failed for $1"
    else
      @milpa.log info "post-upgrade hook skipped"
    fi
  fi
}

if [[ "$MILPA_ARG_PATH" ]]; then
  upgrade_repo "$MILPA_ARG_PATH"
  exit
fi

@milpa.log info "Upgrading all cloned repos"
while read -r clone; do
  upgrade_repo "$clone" success
done < <(milpa itself repo list --cloned --paths-only)
@milpa.log complete "All cloned repos upgraded"
