---
agent: 'agent'
model: Claude Sonnet 4
tools: ['codebase']
description: 'Generate comprehensive tests for Go code with multiple testing scenarios'
---

Your goal is to create comprehensive test coverage for Go functions, methods, or packages.

Analyze the target code and create:

## 1. Unit Tests
- Test all public functions and methods
- Cover both success and error scenarios
- Use table-driven tests for multiple input scenarios
- Test edge cases and boundary conditions
- Include tests for all error conditions

## 2. HTTP Handler Tests
- Test all HTTP endpoints with different request types
- Validate response status codes and body content
- Test authentication and authorization scenarios
- Include tests for malformed requests and validation errors
- Use `httptest.ResponseRecorder` for handler testing

## 3. Service Layer Tests
- Mock external dependencies (database, APIs)
- Test business logic thoroughly
- Include error propagation tests
- Test concurrent access scenarios if applicable
- Validate input validation and sanitization

## 4. Integration Tests (when appropriate)
- Test complete request/response flows
- Use test database or in-memory implementations
- Test error scenarios across layers
- Include performance tests for critical paths

Test Structure Requirements:
* Use descriptive test names: `Test_FunctionName_Scenario_ExpectedResult`
* Organize tests using subtests with `t.Run()`
* Follow Arrange-Act-Assert pattern
* Create test helpers marked with `t.Helper()`
* Use `t.Cleanup()` for test resource cleanup
* Include test fixtures for complex scenarios
* Mock external dependencies appropriately
* Test context cancellation and timeouts
* Validate all error messages and types
* Use meaningful assertions with clear failure messages

For each test function:
1. **Arrange**: Set up test data, mocks, and dependencies
2. **Act**: Execute the function under test
3. **Assert**: Verify the expected results and side effects

Include tests for:
- Valid inputs with expected outputs
- Invalid inputs with appropriate errors
- Nil pointer scenarios
- Empty/zero values
- Boundary conditions (min/max values)
- Concurrent access (if applicable)
- Context cancellation and timeouts
- Resource cleanup and error recovery