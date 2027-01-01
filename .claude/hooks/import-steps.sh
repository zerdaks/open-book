#!/bin/sh
# SessionStart hook: show the steps to import a chapter, a border and a claim as a
# systemMessage, with shell commands in green and skills in yellow.

esc=$(printf '\033')
bold="${esc}[1m"
green="${esc}[32m"
yellow="${esc}[33m"
reset="${esc}[0m"

# The first line follows Claude Code's own label, so it is left empty.
jq -Rs '{systemMessage: rtrimstr("\n")}' <<END

${bold}Chapter${reset}
  ${green}just import genesis-1${reset}
  ${yellow}/add-chapter genesis-1${reset}
  ${green}just write${reset}
  ${green}just relations${reset}
${bold}Border${reset}
  ${yellow}/add-borders genesis-1${reset}
  ${green}just relations${reset}
${bold}Claim${reset}
  ${yellow}/add-claim "<quote>"${reset}
  ${green}just relations${reset}
${bold}Finish${reset}
  ${green}just check lint test build${reset}
END
