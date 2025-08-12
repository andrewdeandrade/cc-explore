# GridTelemetry TODO List

This file tracks outstanding tasks, known issues, and planned improvements for the GridTelemetry project.

## Legend
- 🔴 **High Priority** - Critical issues affecting core functionality
- 🟡 **Medium Priority** - Important improvements or non-critical bugs  
- 🟢 **Low Priority** - Nice-to-have features or minor optimizations
- 🔧 **Technical Debt** - Code quality improvements
- 📋 **Documentation** - Missing or outdated documentation

---

## Active Issues

### 🟡 Concurrent Update Conflict Handling
**Issue ID:** `CONCURRENT-001`  
**Status:** Investigated  
**Priority:** Medium  
**Component:** Data Layer / Business Logic  

**Description:**
E2E tests for concurrent sensor updates are failing. The test creates a sensor and then performs two simultaneous HTTP PUT requests to update the same sensor. The expectation is that at least one update should succeed (graceful concurrent handling), but currently both updates are failing.

**Current Behavior:**
- Both concurrent HTTP updates to the same sensor fail
- No error messages are logged for the failed updates  
- Test assertion fails: "At least one concurrent update should succeed"

**Investigation Notes:**
- Basic error handling infrastructure is in place
- HTTP and gRPC error conversion working correctly for other scenarios
- Issue appears to be specific to async/concurrent operations
- May require database-level optimistic locking or transaction handling
- Could be related to request timeout, database connection pooling, or validation logic

**Test Location:** `e2e/tests/error_scenarios_test.go:215-255`

**Possible Solutions to Investigate:**
1. Implement optimistic locking with version numbers/timestamps in database schema
2. Add proper transaction handling for update operations
3. Investigate HTTP client timeout settings and connection pooling
4. Add detailed logging to concurrent update code paths
5. Consider implementing retry logic with exponential backoff

**Acceptance Criteria:**
- At least one of two concurrent updates to the same sensor succeeds
- System handles concurrent modifications gracefully without data corruption
- Appropriate error messages returned for failed concurrent operations
- E2E test `TestErrorScenarios/ConcurrentConflicts` passes

---

## Completed Recently ✅

### Fixed Empty UUID in HTTP Responses
- **Completed:** 2025-08-12
- **Issue:** HTTP REST API responses were returning empty UUIDs
- **Solution:** Fixed HTTP response format conversion and container rebuild process

### Fixed Nonexistent Sensor Error Handling  
- **Completed:** 2025-08-12
- **Issue:** gRPC operations on nonexistent sensors weren't returning errors
- **Solution:** Updated gRPC client to convert business logic errors to Go errors

### Fixed Invalid Spatial Query Validation
- **Completed:** 2025-08-12  
- **Issue:** Invalid bounding boxes and spatial queries weren't being rejected
- **Solution:** Added proper validation for bounding boxes, radius, and polygon queries

---

## Backlog

### 🔧 Remove Debug Output
**Priority:** Low  
**Component:** Logging  
**Description:** Clean up any remaining debug print statements from recent development work.

### 📋 Update API Documentation
**Priority:** Medium  
**Component:** Documentation  
**Description:** Update OpenAPI/Swagger documentation to reflect recent HTTP endpoint changes and error response formats.

### 🟢 Implement Metrics Collection
**Priority:** Low  
**Component:** Observability  
**Description:** Add detailed metrics for concurrent operations, error rates, and response times.

---

## How to Use This TODO List

### Adding New Items
1. Choose appropriate priority level (🔴🟡🟢🔧📋)
2. Assign unique issue ID using format: `COMPONENT-###`
3. Include all relevant sections: Description, Current Behavior, Acceptance Criteria
4. Reference specific code locations when applicable

### Updating Items  
- Move completed items to "Completed Recently" section with completion date
- Update status and add investigation notes as work progresses
- Archive old completed items to keep file manageable

### Integration with Development
- Reference issue IDs in commit messages: `fix: resolve concurrent updates (CONCURRENT-001)`
- Link to specific lines in code: `internal/data/sensor.go:184`
- Update TODO.md in same PR that addresses the issue

---

*Last Updated: 2025-08-12*
*Next Review: 2025-08-19*