---
applyTo: "**/*.go,**/api/**,**/internal/**"
description: "Security best practices and guidelines for secure Go development"
---

# Security Guidelines

Implement security best practices to protect against common vulnerabilities and ensure robust application security.

## Input Validation and Sanitization

- Validate all external input from HTTP requests, databases, and files
- Use strong typing to prevent invalid states
- Sanitize data before using in SQL queries to prevent injection
- Validate and escape data for different contexts (HTML, JSON, shell)
- Implement input length limits and format validation
- Use allowlists rather than denylists for input validation
- Validate file uploads and restrict file types and sizes

## Authentication and Authorization

- Implement proper authentication mechanisms (JWT, OAuth, session-based)
- Use secure session management with proper timeout and invalidation
- Implement role-based access control (RBAC) consistently
- Protect sensitive endpoints with proper authorization checks
- Use principle of least privilege for user permissions
- Implement account lockout mechanisms for brute force protection
- Log authentication and authorization events for monitoring

## Cryptography and Data Protection

- Use Go standard library crypto packages for cryptographic operations
- Never implement custom cryptographic algorithms
- Use crypto/rand for secure random number generation
- Store passwords using bcrypt, scrypt, or argon2
- Use HTTPS/TLS for all network communication
- Implement proper key management and rotation
- Encrypt sensitive data at rest and in transit

## Error Handling and Information Disclosure

- Avoid exposing sensitive information in error messages
- Log detailed errors internally while showing generic messages to users
- Implement proper error handling to prevent information leakage
- Avoid stack traces in production error responses
- Use structured logging for security events and errors
- Implement rate limiting for error-prone operations

## API Security

- Implement proper HTTP security headers (HSTS, CSP, X-Frame-Options)
- Use CORS policy restrictions appropriately
- Implement request rate limiting and throttling
- Validate Content-Type headers and request formats
- Use proper HTTP status codes without information disclosure
- Implement API versioning and deprecation strategies
- Log and monitor API access patterns

## Database Security

- Use parameterized queries to prevent SQL injection
- Implement proper database access controls and permissions
- Avoid storing sensitive data in plain text
- Use database connection pooling securely
- Implement proper transaction isolation levels
- Regular database security updates and patches
- Monitor database access and query patterns

## Dependency Management

- Regularly update dependencies for security patches
- Use `go mod tidy` to remove unused dependencies
- Audit third-party dependencies for known vulnerabilities
- Pin dependency versions for reproducible builds
- Use minimal base images for Docker containers
- Scan container images for vulnerabilities
- Implement dependency vulnerability scanning in CI/CD

## Configuration Security

- Store secrets in environment variables or secure vaults
- Never commit secrets or credentials to version control
- Use different configurations for different environments
- Implement proper secret rotation mechanisms
- Validate configuration values on application startup
- Use secure default configurations
- Implement configuration change auditing

## Monitoring and Incident Response

- Implement comprehensive security logging
- Monitor for suspicious activities and access patterns
- Set up alerts for security events and anomalies
- Implement proper incident response procedures
- Regular security testing and vulnerability assessments
- Document security procedures and contacts
- Practice incident response scenarios