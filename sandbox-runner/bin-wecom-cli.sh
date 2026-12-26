#!/bin/sh
set -eu
exec node /opt/harnessrun/bin/wecom-cli-wrapper.mjs "$@"
