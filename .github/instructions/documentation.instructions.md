---
applyTo: "**/*.go,**/*.md,**/docs/**"
description: "Documentation standards for clear and maintainable code documentation"
---

# Documentation Guidelines

Maintain clear, comprehensive documentation that helps developers understand and use the codebase effectively.

## Code Documentation

- Document all exported symbols (types, functions, methods, constants, variables)
- Start documentation comments with the symbol name
- Write documentation in complete sentences using English
- Explain the purpose, behavior, and usage of the symbol
- Include examples in documentation when helpful for complex APIs
- Document parameters, return values, and any side effects
- Explain any non-obvious behavior or edge cases

## API Documentation

- Document all HTTP endpoints with clear descriptions
- Include request and response examples
- Document authentication and authorization requirements
- Specify expected status codes and error responses
- Document rate limiting and usage constraints
- Keep API documentation synchronized with implementation
- Use OpenAPI/Swagger specifications for formal API documentation

## Package Documentation

- Start package documentation with "Package [name] ..."
- Describe the package's purpose and main functionality
- Include usage examples for complex packages
- Document any package-level configuration or initialization
- Explain the package's relationship to other packages
- Include links to relevant external documentation

## README Documentation

- Include clear project description and purpose
- Provide step-by-step setup and installation instructions
- Document prerequisites and system requirements
- Include usage examples and common workflows
- Document configuration options and environment variables
- Provide troubleshooting section for common issues
- Include contribution guidelines and development setup

## Architecture Documentation

- Document system architecture and design decisions
- Explain the purpose of each major package/module
- Document data flow and service interactions
- Include architecture diagrams when helpful
- Document deployment and infrastructure requirements
- Explain database schema and migration strategies

## Comment Guidelines

- Prioritize self-documenting code over excessive comments
- Write comments to explain why, not what
- Use comments to explain complex business logic
- Document assumptions and constraints
- Avoid obvious or redundant comments
- Keep comments up-to-date with code changes
- Use TODO comments sparingly and include issue references

## Documentation Maintenance

- Update documentation when making code changes
- Review documentation during code reviews
- Remove obsolete documentation promptly
- Validate documentation examples and links regularly
- Use consistent terminology throughout documentation
- Follow project documentation style guide

## External Dependencies

- Document third-party library usage and rationale
- Include version requirements and compatibility notes
- Document any library-specific configuration
- Explain integration patterns and best practices
- Note any security considerations or limitations