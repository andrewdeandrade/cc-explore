# Pull Request

## Description

Brief description of the changes in this PR.

## Type of Change

- [ ] Bug fix (non-breaking change which fixes an issue)
- [ ] New feature (non-breaking change which adds functionality)
- [ ] Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] Documentation update
- [ ] Performance improvement
- [ ] Code refactoring

## Testing

- [ ] Unit tests pass: `./build.sh test-unit`
- [ ] Integration tests pass: `./build.sh test-integration` 
- [ ] All tests pass: `./build.sh test`
- [ ] Linting passes: `./build.sh lint`
- [ ] Security checks pass: `./build.sh security`
- [ ] Full validation passes: `./build.sh validate`

## Database Changes

- [ ] No database changes
- [ ] Schema changes included and documented
- [ ] Migration scripts provided
- [ ] PostGIS spatial indexes updated if needed

## Documentation

- [ ] Code is self-documenting with clear function/variable names
- [ ] Complex logic includes comments explaining the "why"
- [ ] API changes documented in relevant files
- [ ] README updated if needed
- [ ] Architecture documentation updated if needed

## Checklist

- [ ] My code follows the style guidelines in `CLAUDE.md`
- [ ] I have performed a self-review of my own code
- [ ] I have made corresponding changes to the documentation
- [ ] My changes generate no new warnings or errors
- [ ] I have added tests that prove my fix is effective or that my feature works
- [ ] New and existing unit tests pass locally with my changes
- [ ] Any dependent changes have been merged and published

## Deployment

- [ ] Changes are backward compatible
- [ ] Environment variables added/updated are documented
- [ ] Docker image builds successfully: `./build.sh docker-build`
- [ ] Configuration changes documented

## Additional Notes

Add any additional context about the PR here.

---

**Before submitting:** Run `./build.sh validate` to ensure all checks pass.