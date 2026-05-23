package hook

const hookScript = `#!/bin/sh
# Sigil pre-commit hook — blocks commits with critical secrets

if command -v sigil >/dev/null 2>&1; then
    sigil scan . --exit-code
    exit $?
else
    echo "sigil not found, skipping secret scan"
    exit 0
fi
`
