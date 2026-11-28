#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright © 2021 Roberto Hidalgo <milpa@un.rob.mx>

bats_require_minimum_version 1.5.0

function _common_setup () {
  cd "$XDG_DATA_HOME" || exit 2
}

function _suite_setup() {
  return
}

function _debug {
  echo "$@" >&3
}

function fixture() {
  echo "$PROJECT_ROOT/test/fixtures/$1"
}
