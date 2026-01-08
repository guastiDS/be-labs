# GitHub Copilot Instructions

These instructions help GitHub Copilot understand your project and coding preferences.

## Project Overview

This is a Go REST API service with AWS Lambda support, built using clean architecture principles. The project includes:

- REST API endpoints in `cmd/api/`
- AWS Lambda handlers in `cmd/lambda/`
- Business logic in `internal/` packages
- Reusable components in `pkg/`
- Database migrations and health checks
- Docker containerization and load testing

## General Coding Principles

- Write simple, clear, and idiomatic Go code
- Follow clean architecture patterns with clear separation of concerns
- Prioritize readability and maintainability over cleverness
- Use descriptive names for variables, functions, and types
- Document exported symbols and complex logic
- Write comprehensive tests for all business logic
- Handle errors explicitly and provide meaningful error messages
- Follow security best practices for API development

## File Structure Guidelines

- `cmd/`: Main applications (API server, Lambda functions)
- `internal/`: Private application code
- `pkg/`: Public library code that could be imported by other projects
- `docs/`: Documentation and API specifications
- `scripts/`: Build and deployment scripts
- `loadtest/`: Performance testing scripts

## Code Review Focus Areas

- Error handling completeness
- Security vulnerabilities (input validation, authentication)
- Performance considerations (database queries, memory usage)
- Test coverage for new functionality
- API design consistency
- Documentation updates

Refer to the specific instruction files in `.github/instructions/` for detailed language and domain-specific guidelines.