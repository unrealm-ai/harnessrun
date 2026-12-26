#!/bin/sh
# Add only supported CLI options; Pi remains unmodified.
if [ -n "${HARNESSRUN_SKILL_PATHS_FILE:-}" ]; then
  while IFS= read -r skill; do
    [ -z "$skill" ] || set -- "$@" --skill "$skill"
  done < "$HARNESSRUN_SKILL_PATHS_FILE"
fi
if [ -n "${HARNESSRUN_POLICY_EXTENSION:-}" ]; then
  set -- "$@" -e "$HARNESSRUN_POLICY_EXTENSION"
fi
if [ -n "${HARNESSRUN_HUMAN_TOOLS_EXTENSION:-}" ]; then
  set -- "$@" -e "$HARNESSRUN_HUMAN_TOOLS_EXTENSION"
fi
if [ -n "${HARNESSRUN_CHAT_CONTEXT_EXTENSION:-}" ]; then
  set -- "$@" -e "$HARNESSRUN_CHAT_CONTEXT_EXTENSION"
fi
if [ "${HARNESSRUN_PLAN_ONLY:-}" = 1 ]; then
  exec "$HARNESSRUN_PI_BINARY" --no-builtin-tools --no-skills --no-prompt-templates --no-extensions "$@"
fi
if [ -n "${HARNESSRUN_CHAT_COMPACTION_EXTENSION:-}" ]; then
  set -- "$@" -e "$HARNESSRUN_CHAT_COMPACTION_EXTENSION"
fi
exec "$HARNESSRUN_PI_BINARY" --no-builtin-tools --no-skills --no-prompt-templates --no-extensions -e builtin:mcp "$@"
