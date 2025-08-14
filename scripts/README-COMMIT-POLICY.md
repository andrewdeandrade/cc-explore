# Commit Safety Policy

## For Claude Code Assistant

**🚫 CRITICAL: Never use `git commit --no-verify` without explicit user permission**

## The Problem
The `--no-verify` flag bypasses ALL quality checks:
- Linting (golangci-lint, shellcheck)
- Unit tests
- E2E tests
- Code formatting
- Security scans

## The Solution

### Normal Commits (Always Use This)
```bash
git commit -m "your message"
```

### Emergency Exception Process
1. **Ask user first**: "I need to use --no-verify because [specific reason]. May I have permission?"
2. **Wait for explicit YES**
3. **If granted**: `touch .allow-no-verify`
4. **Make commit**: `git commit --no-verify -m "message"`
5. **Immediately after**: `rm .allow-no-verify`

### Alternative: Use Safe Commit Script
```bash
git safe-commit -m "message"                    # Normal commit
git safe-commit --no-verify -m "emergency"     # Only works with .allow-no-verify file
```

## Why This Matters
- Maintains code quality standards
- Catches real issues before they reach main branch
- Follows professional development practices
- Prevents technical debt accumulation

**Remember: If hooks fail, fix the issues - don't bypass them!**
