---
applyTo: "**/*.go,**/*.md,**/workflows/**"
description: "Code review standards and GitHub review guidelines"
---

# Code Review Guidelines

Ensure high code quality, maintainability, and knowledge sharing through effective code reviews.

## Review Focus Areas

### Functionality and Logic
- Verify that code correctly implements the intended functionality
- Check for edge cases and error handling completeness
- Ensure proper input validation and boundary conditions
- Review business logic accuracy and consistency
- Validate that changes don't introduce regressions

### Code Quality and Style
- Follow Go idiomatic patterns and community standards
- Check for clear, descriptive naming conventions
- Verify proper code organization and package structure
- Ensure consistent formatting (gofmt, goimports)
- Review for unnecessary complexity or overengineering

### Security Considerations
- Review for potential security vulnerabilities
- Verify proper input sanitization and validation
- Check authentication and authorization implementations
- Review for information disclosure in error messages
- Ensure secrets are not hardcoded or exposed

### Performance Impact
- Review for potential performance bottlenecks
- Check for unnecessary allocations or inefficient algorithms
- Verify proper resource management and cleanup
- Review database query efficiency and N+1 problems
- Consider scalability implications of changes

## Testing Requirements

### Test Coverage
- Ensure new functionality includes comprehensive tests
- Verify both positive and negative test scenarios
- Check for proper test isolation and cleanup
- Review test naming and organization
- Ensure tests are deterministic and not flaky

### Test Quality
- Verify tests actually validate the intended behavior
- Check for appropriate use of mocks and test doubles
- Ensure tests are maintainable and readable
- Review test data and fixture appropriateness
- Validate integration test coverage for critical paths

## Documentation Review

### Code Documentation
- Verify all exported symbols are properly documented
- Check for clear and accurate package documentation
- Review inline comments for complex logic
- Ensure examples are included for complex APIs
- Validate documentation accuracy and completeness

### API Documentation
- Review API specification updates for endpoint changes
- Verify request/response examples are accurate
- Check for proper error response documentation
- Ensure authentication requirements are documented
- Validate OpenAPI/Swagger specification updates

## Review Process Guidelines

### Reviewer Responsibilities
- Provide constructive, specific feedback
- Explain the reasoning behind suggested changes
- Distinguish between required changes and suggestions
- Be respectful and collaborative in feedback
- Review for learning opportunities and knowledge sharing

### Pull Request Standards
- Keep pull requests focused and reasonably sized
- Write clear, descriptive commit messages
- Include comprehensive PR description with context
- Link related issues and provide testing instructions
- Update documentation as part of the same PR

### Review Workflow
- Review code promptly to maintain development velocity
- Use GitHub review features (comments, suggestions, approvals)
- Request changes for significant issues or missing requirements
- Approve when code meets quality standards
- Re-review after changes are made

## Common Review Checklist

### Go-Specific Items
- [ ] Proper error handling without ignored errors
- [ ] No goroutine leaks or race conditions
- [ ] Appropriate use of channels vs mutexes
- [ ] Proper defer usage for resource cleanup
- [ ] Correct interface usage and design
- [ ] No duplicate package declarations

### General Quality Items
- [ ] Clear, descriptive variable and function names
- [ ] Appropriate abstraction levels
- [ ] DRY principle followed without over-abstraction
- [ ] SOLID principles applied appropriately
- [ ] No magic numbers or hardcoded values
- [ ] Proper separation of concerns

### Security and Reliability
- [ ] Input validation implemented
- [ ] SQL injection prevention
- [ ] XSS and CSRF protection where applicable
- [ ] Proper error handling without information disclosure
- [ ] Resource limits and timeouts configured
- [ ] Logging includes necessary information for debugging

## Feedback Guidelines

### Providing Feedback
- Be specific about what needs to change and why
- Suggest concrete improvements or alternatives
- Reference style guides, documentation, or best practices
- Balance criticism with positive acknowledgment
- Focus on the code, not the person

### Receiving Feedback
- Be open to feedback and different perspectives
- Ask for clarification when feedback is unclear
- Explain your reasoning for design decisions
- Make requested changes or provide counter-arguments
- Thank reviewers for their time and input