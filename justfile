set quiet

BOLD := `printf "\033[1m"`
RED := `printf "\033[31m"`
RESET := `printf "\033[0m"`

[private]
default:
    just --list

# Install dependencies
[group('setup')]
install: githooks
    brew install go
    brew install betterleaks # the pre-push hook's secret scan
    brew install shellcheck # run by `just lint`
    brew install jq # run by .claude/hooks/openspec-summary.sh
    brew install opa # checks data against rules
    brew install node # runs the site, its checks and its tests, and provides npm for openspec
    npm install -g @fission-ai/openspec
    go install github.com/mfridman/tparse@latest
    curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.15.0
    cd site && npm ci

# Install Git hooks
[group('setup')]
[private]
githooks:
    git config core.hooksPath hooks

# Update dependencies
[group('setup')]
update:
    echo "{{RED}}{{BOLD}}Updating dependencies...{{RESET}}"
    go get -u -t ./... # -t includes test-only dependencies such as testify
    go mod tidy
    cd site && npm update

# Run tests
[group('dev')]
test:
    echo "{{RED}}{{BOLD}}Running Go tests...{{RESET}}"
    go test -count=1 -cover ./... -json | tparse -progress -format plain # -count=1 disables test caching
    echo "{{RED}}{{BOLD}}Running TypeScript tests...{{RESET}}"
    cd site && npm test -- --coverage
    echo "{{RED}}{{BOLD}}Running rule tests...{{RESET}}"
    just eval-rules 'data.checks_test.failed[_]'
    echo "{{RED}}{{BOLD}}Running relation tests...{{RESET}}"
    opa test relations
    echo "{{RED}}{{BOLD}}Checking docs/relations.json against the notes...{{RESET}}"
    just eval-relations | diff docs/relations.json - || { echo "docs/relations.json is out of date: run just relations"; exit 1; }

# Lint, type-check and check formatting
[group('dev')]
lint:
    echo "{{RED}}{{BOLD}}Linting code...{{RESET}}"
    # golangci-lint runs go vet among its defaults.
    golangci-lint run ./...
    cd site && npm run lint
    cd site && npm run lint:css
    cd site && npm run check
    cd site && npx prettier --check src eslint.config.js stylelint.config.js .htmlvalidate.mjs astro.config.mjs vitest.config.ts
    git ls-files '*.sh' '*.bash' '*hooks/*' | xargs shellcheck
    opa fmt --list --fail rules relations

# Write the site's page data from the vault, then run the site locally
[group('dev')]
run:
    echo "{{RED}}{{BOLD}}Writing the site's page data...{{RESET}}"
    go run ./cmd/site
    cd site && ASTRO_TELEMETRY_DISABLED=1 npm run start

# Write the site's page data from the vault, then build the site into site/dist and check its HTML
[group('dev')]
build:
    echo "{{RED}}{{BOLD}}Writing the site's page data...{{RESET}}"
    go run ./cmd/site
    cd site && ASTRO_TELEMETRY_DISABLED=1 npm run build
    cd site && npx html-validate 'dist/**/*.html'

# Download every source into tmp/sources
[group('vault')]
fetch:
    echo "{{RED}}{{BOLD}}Fetching sources...{{RESET}}"
    scripts/fetch.sh

# Download one work that claims quote, by its URL in scripts/fetch-work.sh, into tmp/works
[group('vault')]
fetch-work url:
    echo "{{RED}}{{BOLD}}Fetching {{url}}...{{RESET}}"
    scripts/fetch-work.sh '{{url}}'

# Gather what the sources say about one chapter, such as genesis-12, into docs/briefs
[group('vault')]
import chapter:
    echo "{{RED}}{{BOLD}}Gathering {{chapter}}...{{RESET}}"
    go run ./cmd/import {{chapter}}

# Write every chapter's notes from docs/briefs, docs/decisions and docs/highlights.yaml
[group('vault')]
write:
    echo "{{RED}}{{BOLD}}Writing the notes...{{RESET}}"
    go run ./cmd/write

# Work out what the notes don't say themselves, such as a person's children, into docs/relations.json
[group('vault')]
relations:
    echo "{{RED}}{{BOLD}}Working out the relations...{{RESET}}"
    just eval-relations > docs/relations.json

# Print what the notes don't say themselves, such as a person's children
[group('vault')]
[private]
eval-relations:
    mkdir -p tmp
    go run ./cmd/ruledata > tmp/ruledata.yaml
    opa eval --format pretty --data relations --data tmp/ruledata.yaml data.relations.file

# Check the vault, the decisions and the field mappings
[group('vault')]
check:
    echo "{{RED}}{{BOLD}}Checking the vault, the decisions and the field mappings...{{RESET}}"
    go run ./cmd/check
    just eval-rules 'data.checks.problem[_]'

# Look up the Wikidata IDs in a file, such as docs/decisions/genesis-12.yaml
[group('vault')]
wikidata file:
    echo "{{RED}}{{BOLD}}Looking up the Wikidata IDs in {{file}}...{{RESET}}"
    go run ./cmd/wikidata {{file}}

# Print what a query finds in the rules, and fail if it finds anything
[group('vault')]
[private]
eval-rules query:
    mkdir -p tmp
    go run ./cmd/ruledata > tmp/ruledata.yaml
    opa eval --format raw --fail-defined --data rules --data tmp/ruledata.yaml '{{query}}'
