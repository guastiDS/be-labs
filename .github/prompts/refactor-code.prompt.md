---
agent: 'agent'
model: Claude Sonnet 4
tools: ['codebase', 'usages']
description: 'Refactor Go code for improved design, performance, and maintainability'
---

Refactor the specified code to improve design, performance, maintainability, or adherence to Go best practices.

Before refactoring, analyze:
- Current code structure and patterns
- Performance bottlenecks or inefficiencies
- Maintainability and readability issues
- Code duplication and violation of DRY principle
- Adherence to SOLID principles and Go idioms

## Refactoring Strategies

### 1. Extract Functions/Methods
- Break down large functions into smaller, focused units
- Extract common logic into reusable functions
- Improve function naming and parameter design
- Reduce cyclomatic complexity

### 2. Improve Error Handling
- Implement consistent error wrapping patterns
- Create domain-specific error types
- Improve error context and debugging information
- Eliminate error suppression without justification

### 3. Optimize Performance
- Reduce memory allocations in hot paths
- Implement efficient algorithms and data structures
- Optimize database queries and I/O operations
- Improve concurrency patterns and goroutine usage

### 4. Enhance Testability
- Extract interfaces for external dependencies
- Implement dependency injection patterns
- Reduce coupling between components
- Make functions pure when possible

### 5. Improve Code Organization
- Better package structure and responsibilities
- Reduce circular dependencies
- Improve separation of concerns
- Follow clean architecture principles

## Refactoring Process

1. **Identify Issues**: Clearly document what needs improvement
2. **Plan Changes**: Outline the refactoring approach
3. **Maintain Behavior**: Ensure functionality remains unchanged
4. **Improve Design**: Apply Go best practices and patterns
5. **Update Tests**: Modify tests to work with new structure
6. **Validate Changes**: Ensure no regressions introduced

## Safety Guidelines

- **Preserve existing behavior**: Don't change functionality during refactoring
- **Maintain backward compatibility**: Keep public APIs stable unless explicitly changing them
- **Update related code**: Ensure all callers and dependencies are updated
- **Test thoroughly**: Run existing tests and add new ones as needed
- **Refactor incrementally**: Make small, focused changes rather than large rewrites

## Common Refactoring Patterns

### Extract Interface
```go
// Before: Tight coupling to concrete type
// After: Depend on interface for better testability
```

### Replace Magic Numbers
```go
// Before: Hardcoded values scattered throughout code
// After: Named constants with clear meaning
```

### Simplify Conditional Logic
```go
// Before: Complex nested if-else chains
// After: Early returns and guard clauses
```

### Optimize String Operations
```go
// Before: Multiple string concatenations
// After: strings.Builder or single formatting
```

Provide the refactored code with:
- **Clear explanation** of changes made
- **Reasoning** for each refactoring decision
- **Performance impact** analysis if applicable
- **Migration notes** for breaking changes
- **Updated tests** reflecting the new structure