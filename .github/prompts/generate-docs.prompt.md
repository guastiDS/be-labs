---
agent: 'agent'
model: Claude Sonnet 4
tools: ['codebase']
description: 'Generate comprehensive documentation for Go code and APIs'
---

Generate comprehensive documentation for Go packages, APIs, and system components.

Create documentation that includes:

## 1. Package Documentation
- Package purpose and main functionality
- Usage examples and code samples
- Installation and setup instructions
- Dependencies and requirements
- Configuration options and environment variables

## 2. API Documentation
- Endpoint descriptions and purposes
- Request/response schemas with examples
- Authentication and authorization requirements
- Error codes and response formats
- Rate limiting and usage guidelines
- OpenAPI/Swagger specifications

## 3. Code Documentation
- Godoc-compatible comments for all exported symbols
- Function and method descriptions with parameter explanations
- Return value descriptions and error conditions
- Usage examples for complex APIs
- Performance characteristics and limitations

## 4. Architecture Documentation
- System overview and component interactions
- Database schema and relationships
- Deployment architecture and infrastructure
- Configuration management and secrets handling
- Monitoring and logging strategies

## Documentation Structure

### README.md
```markdown
# Project Name

## Overview
Brief project description and purpose

## Features
Key functionality and capabilities

## Installation
Step-by-step setup instructions

## Usage
Basic usage examples and common workflows

## API Reference
Link to detailed API documentation

## Configuration
Environment variables and configuration options

## Contributing
Development setup and contribution guidelines
```

### Package Documentation (doc.go)
```go
/*
Package [name] provides [functionality].

[Detailed description of package purpose and main use cases]

Basic Usage:

    [code example]

Advanced Usage:

    [more complex example]

[Additional notes, limitations, or important information]
*/
package [name]
```

### API Documentation
- Generate OpenAPI 3.0 specification
- Include request/response examples
- Document authentication schemes
- Add error response schemas
- Include rate limiting information

## Documentation Standards

### Writing Style
- Use clear, concise language
- Write in present tense
- Be specific and actionable
- Include context and rationale
- Use consistent terminology

### Code Examples
- Provide working, tested examples
- Show both basic and advanced usage
- Include error handling patterns
- Use realistic, meaningful data
- Keep examples focused and concise

### API Documentation
- Document all endpoints completely
- Include authentication requirements
- Show request/response examples
- Document error scenarios
- Include usage limits and constraints

### Architecture Docs
- Use diagrams for complex systems
- Explain design decisions and trade-offs
- Document integration points
- Include deployment instructions
- Describe monitoring and troubleshooting

Generate documentation that:
- **Helps new developers** understand and use the code quickly
- **Provides complete reference** for all functionality
- **Includes practical examples** for common use cases
- **Stays up-to-date** with code changes
- **Follows Go documentation** conventions and best practices