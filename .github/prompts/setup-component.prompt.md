---
agent: 'agent'
model: Claude Sonnet 4
tools: ['codebase']
description: 'Generate a new Go service component with complete implementation'
---

Your goal is to create a complete Go service component following the project's clean architecture patterns.

Ask for the component details if not provided:
- Component name (e.g., "user", "order", "payment")
- Primary entity fields and types
- Required operations (CRUD, custom business logic)
- External dependencies (database, APIs)

Generate the following files in the appropriate directories:

## 1. Domain Model (`pkg/domains/{component}/model.go`)
- Define the main entity struct with appropriate Go types
- Include validation tags for input validation
- Add JSON tags for API serialization
- Define any related types (enums, embedded structs)
- Include domain-specific error types

## 2. Service Interface and Implementation (`pkg/domains/{component}/service.go`)
- Define service interface with business operations
- Implement service struct with dependencies
- Include proper error handling and validation
- Add logging for important operations
- Implement business logic following domain rules

## 3. HTTP Transport Layer (`pkg/domains/{component}/transport/http.go`)
- Create HTTP handlers for all service operations
- Implement proper request/response DTOs
- Add input validation and error handling
- Include appropriate HTTP status codes
- Add middleware for authentication if needed

## 4. API Endpoint Registration (`pkg/domains/{component}/endpoint.go`)
- Define endpoint configuration
- Create route registration function
- Include middleware setup
- Add request/response documentation
- Implement proper HTTP method routing

Requirements:
* Follow the existing project structure in `pkg/domains/`
* Use the same patterns as existing components
* Include comprehensive error handling
* Add appropriate logging throughout
* Follow Go naming conventions and documentation standards
* Include TODO comments for database implementation
* Use interfaces for external dependencies
* Implement proper context handling for cancellation
* Add input validation using struct tags
* Follow RESTful API design principles