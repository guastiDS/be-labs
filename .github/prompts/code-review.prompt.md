---
agent: 'agent'
model: Claude Sonnet 4
tools: ['codebase']
description: 'Comprehensive code review analysis and feedback'
---

Provide a thorough code review focusing on Go best practices, security, and maintainability.

Analyze the provided code and give feedback on:

## 1. Code Quality and Style
- Go idiomatic patterns and conventions
- Naming clarity and consistency
- Code organization and structure
- Error handling completeness and patterns
- Documentation quality for exported symbols

## 2. Functionality and Logic
- Correctness of implementation
- Edge case handling
- Business logic accuracy
- Input validation completeness
- Proper use of Go language features

## 3. Security Analysis
- Input sanitization and validation
- SQL injection prevention
- Authentication and authorization checks
- Information disclosure in error messages
- Resource access controls

## 4. Performance Considerations
- Memory allocation patterns
- Goroutine usage and potential leaks
- Database query efficiency
- Resource management and cleanup
- Potential bottlenecks or scaling issues

## 5. Testing Coverage
- Test completeness for new functionality
- Test quality and maintainability
- Mock usage and test isolation
- Coverage of error scenarios
- Integration test appropriateness

## 6. Architecture and Design
- Adherence to clean architecture principles
- Separation of concerns
- Interface design and usage
- Dependency management
- Package organization and imports

Provide feedback in this format:

### ✅ Strengths
- List positive aspects of the code
- Highlight good practices and patterns
- Acknowledge well-implemented features

### ⚠️ Issues to Address
- **Critical**: Security vulnerabilities, functional bugs
- **Important**: Performance issues, maintainability concerns
- **Minor**: Style inconsistencies, documentation improvements

### 💡 Suggestions
- Alternative implementation approaches
- Performance optimization opportunities
- Code simplification possibilities
- Additional testing recommendations

### 📚 References
- Link to relevant Go documentation
- Reference project coding standards
- Cite best practice resources

For each issue or suggestion:
1. **Explain the problem** clearly and specifically
2. **Provide the reasoning** behind the recommendation
3. **Suggest concrete improvements** with examples when helpful
4. **Indicate the priority** (critical, important, minor)

Focus on:
- Actionable feedback with clear next steps
- Educational value for the developer
- Consistency with project standards
- Maintainability and long-term code health