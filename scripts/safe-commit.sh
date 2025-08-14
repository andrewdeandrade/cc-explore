#!/bin/bash
# Safe commit wrapper to prevent --no-verify usage without permission

# Check if --no-verify flag is present in arguments
if [[ "$*" == *"--no-verify"* ]]; then
    echo "🚫 ERROR: --no-verify flag detected!"
    echo ""
    echo "The --no-verify flag bypasses important quality checks including:"
    echo "  • Linting (golangci-lint, shellcheck)"
    echo "  • Unit tests"
    echo "  • E2E tests"
    echo "  • Code formatting"
    echo "  • Security scans"
    echo ""

    # Check if explicit permission file exists
    if [[ -f ".allow-no-verify" ]]; then
        echo "✅ Permission file found. Proceeding with --no-verify..."
        echo "⚠️  Remember to remove .allow-no-verify when done!"
        git commit "$@"
        exit $?
    else
        echo "❌ No permission granted for --no-verify usage."
        echo ""
        echo "If you need to use --no-verify for a valid reason:"
        echo "  1. Ask the user for explicit permission first"
        echo "  2. Create permission: touch .allow-no-verify"
        echo "  3. Make your commit with this script"
        echo "  4. Remove permission: rm .allow-no-verify"
        echo ""
        echo "This safeguard ensures code quality and prevents bypassing critical checks."
        exit 1
    fi
fi

# Normal commit - proceed without restrictions
git commit "$@"
