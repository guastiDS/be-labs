# yby-go-scaffold

A Golang scaffolding tool designed to assist teams in quickly setting up new API projects or workers using Golang on Kubernetes.

## How to Use

1. **Create a New Repository**
   - Go to the [tupi-fintech](https://github.com/organizations/tupi-fintech/repositories/new) organization.
   - Select this repository as a template to create your new project.

   ![Create new repository](docs/assets/new-repository.png)

2. **Clone the Repository**
   - Clone the newly created repository to your local machine.

3. **Update Project References**
   - Replace all references to `yby-go-scaffold` with your new project name `(project-name)`.

4. **Setup the Githooks** 
   - Run command: make setup-hooks

## Synchronizing the Repository

Keep your project synchronized with the template repository by following these steps:

1. Add the template repository as a remote:

   ```bash
   git remote add template https://github.com/tupi-fintech/yby-go-scaffold.git
   ```

2. Sync your repository with the template repository:

   ```bash
   make sync-repository
   ```
   

## GitHub Copilot Configuration

This scaffold includes a comprehensive GitHub Copilot configuration to accelerate Go development with AI-powered assistance.

### 📁 Configuration Structure

```
.github/
├── copilot-instructions.md       # Main project instructions
├── instructions/                 # Specialized instruction files
│   ├── go.instructions.md        # Go-specific best practices
│   ├── testing.instructions.md   # Testing standards
│   ├── security.instructions.md  # Security guidelines
│   └── ...                      # Other domain-specific instructions
├── prompts/                     # Reusable prompt templates
│   ├── setup-component.prompt.md # Generate new components
│   ├── write-tests.prompt.md     # Create test coverage
│   └── ...                      # Other development prompts
├── agents/                      # Specialized chat modes
│   ├── architect.agent.md       # Architecture planning
│   ├── reviewer.agent.md        # Code review assistance
│   └── debugger.agent.md        # Debugging support
└── workflows/
    └── copilot-setup-steps.yml  # GitHub Actions for Coding Agent
```

### 🚀 Using Prompts

Reference prompts in GitHub Copilot Chat using the `@#` syntax:

```bash
# Generate a new service component
@#setup-component Create a user management service with CRUD operations

# Create comprehensive tests
@#write-tests Generate tests for the authentication middleware

# Conduct code review
@#code-review Review this pull request for Go best practices

# Refactor existing code
@#refactor-code Improve the performance of this database query function

# Generate documentation
@#generate-docs Create API documentation for the user endpoints

# Debug issues
@#debug-issue Help me resolve this goroutine leak problem
```

### 🤖 Using Specialized Agents

Switch to specialized chat modes for focused assistance:

```bash
# Architecture planning mode
@#architect Help me design a microservices architecture for user management

# Code review mode  
@#reviewer Review this Go code for security vulnerabilities and performance issues

# Debugging mode
@#debugger Analyze this panic and help me fix the root cause
```

### ⚙️ Auto-Applied Instructions

Instructions automatically apply based on file types:
- **Go files** (`*.go`): Go best practices, performance, and security guidelines
- **Test files** (`*_test.go`): Testing standards and patterns
- **Documentation** (`*.md`): Documentation standards
- **API files**: Security and performance considerations

### 🛠️ GitHub Actions Integration

The `copilot-setup-steps.yml` workflow runs automatically for GitHub Coding Agent environments:
- Sets up Go development environment
- Installs dependencies and verifies modules
- Runs linters and formatters
- Executes tests with race detection
- Builds API server and Lambda handlers
- Performs security scans

### 💡 Usage Examples

#### Generate a New Domain Service
```bash
@#setup-component Create a payment processing service with the following operations:
- Process payment
- Refund payment
- Get payment status
- List payment history
```

#### Comprehensive Code Review
```bash
@#reviewer Please review this pull request focusing on:
- Go idioms and best practices
- Security vulnerabilities
- Performance implications
- Test coverage
```

#### Architecture Planning
```bash
@#architect Plan the architecture for a notification system that needs to:
- Handle multiple notification channels (email, SMS, push)
- Scale to millions of notifications per day
- Provide delivery status tracking
- Support message templates
```

### 🔧 Customization

To customize the configuration for your specific project:

1. **Update project context** in `.github/copilot-instructions.md`
2. **Modify prompts** in `.github/prompts/` to match your workflows
3. **Adjust instructions** in `.github/instructions/` for your coding standards
4. **Customize agents** in `.github/agents/` for your debugging scenarios

### 📚 Learning Resources

- Instructions are based on [awesome-copilot](https://github.com/github/awesome-copilot) community patterns
- Go guidelines follow [Effective Go](https://go.dev/doc/effective_go) and [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
- Security practices align with OWASP guidelines for Go applications

## Updating Dependencies

Ensure your project dependencies stay up to date by following these steps:

1. Run the dependency upgrade tool:

   ```bash
   go-mod-upgrade
   ```

   - Select the dependencies you wish to update.

2. Update the `go.sum` file:

   ```bash
   go mod tidy
   ```

This process ensures your project has the latest dependencies and maintains a clean dependency tree.

## Migration

Use the migration commands on Makefile to create/up/down migrations and seeds.

It is necessary to have the environment variables exported on the terminal to connect to the database.

- DB_USER
- DB_PASS
- DB_NAME
- DB_HOST
- DB_PORT
- DB_SSL_MODE

## Database Configuration

This scaffold supports multiple database engines and provides both native SQL and GORM connections for maximum flexibility.

### Supported Database Engines

#### SQLite (Default)
```env
DB_ENGINE=sqlite
DB_DSN=database.db
```

#### PostgreSQL
```env
DB_ENGINE=postgres
DB_DSN=postgres://user:password@localhost:5432/dbname?sslmode=disable
```

#### Turso (LibSQL)
```env
DB_ENGINE=turso
DB_DSN=libsql://your-database-your-org.turso.io?authToken=your-auth-token
```

For local Turso development (without authentication):
```env
DB_ENGINE=turso
DB_DSN=libsql://localhost:8080
```

### Connection Pool Settings
All database engines support the following connection pool settings:
- `DB_MAX_OPEN`: Maximum number of open connections (default: 10)
- `DB_MAX_IDLE_DURATION`: Maximum idle time for connections (default: 3m)
- `DB_CONNECTION_TIMEOUT`: Connection timeout (default: 5s)

### Usage in Code

The database initialization returns both connections, allowing you to choose the appropriate one:

```go
// Initialize database connections
dbConnections, err := database.Init(ctx, config)
if err != nil {
    log.Fatal("Failed to initialize database:", err)
}

// Use GORM for ORM features, migrations, auto-migrations
var user User
err = dbConnections.GORM.First(&user, 1).Error

// Use native SQL for raw queries, transactions, performance-critical operations
rows, err := dbConnections.SQL.Query("SELECT id, name FROM users WHERE active = ?", true)
defer rows.Close()

// Both connections share the same underlying database and connection pool
```

## Update scaffold to start using yby-tools

1. Set your vscode to run your application localy (not inside the devcontainer.)
2. Run in the folder of your application the command:

   ```sh
      # Fix root permision from devcontainer
      sudo chown -R $USER:$(stat -c "%G" .) .*

      # Create a docker network with name tupi
      docker network create tupi
   ```

3. Clone github [yby-tools](https://github.com/tupi-fintech/yby-tools) on your computer.
4. Enter in the **yby-tools** and run the command:

   ```sh
      # Run all containers
      make up-local

      # Run only specific containesr
      # make up-proxy
      # make up-postgres
      # make up-redis
   ```

5. Make a copy application.env and application.env.sample to application.env.bkp and application.env.sample.bkp
6. Make a copy to docker-compose.yaml to docker-compose.yaml.bkp
7. Do the "Synchronizing the Repository" steps.
8. Copy the application.env.scaffold.sample to application.env and application.env.sample
9. Change the envs on application.env and application.env.sample:

   ```env
      DB_NAME=YOUR_APPLICATION_NAME
      API_NAME=YOUR_APPLICATION_NAME

      # If you are not using a MAC add this env
      # below because 1.24-bullseye is optimized 
      # for MAC
      GO_VERSION=1.24
   ```

10. Add the application.env and application.env.sample others variables that may be on the bkp application.
11. See witch port is avaliable on yby-tools proxy [here](https://github.com/tupi-fintech/yby-tools/blob/main/docker/proxy/external-nginx.conf).
12. Update the application.env and application.env.sample to use the same port that was sent to `yby-tools`:

   ```env
      PROXY_PORT=SAME_AS_SENT_TO_YBY_TOOLS
   ```

13. Copy docker-compose.yaml.sample to docker-compose.yaml
14. Rename the service inside the docker-compose.yaml to what is used on docker-compose.yaml.bkp ( ex: yby-go-scaffold to  yby-service-foo )
15. Update the service ports on docker-compose.yaml to be the same used on yby-tools.
16. Create a new database using the same value on DB_NAME env:
   It can be done using dbeaver or inside yby-tools with Makefile command:
   `make create-db make create-db name=ADD_DB_NAME_HERE`
   ( Do you need the previous data? #inner-source ).
16. Start the devcontainer
17. Run `go mod tidy`
18. Run the migrations
19. To Run the tests you will need to put the ```env TUPI_FINTECH_GITHUB_TOKEN``` (or ask someone to put) in this new project created
20. Run this command `/github subscribe https://github.com/tupi-fintech/yby-project-name pulls` in Slack's #report-github channel to enable pull request notifications for the new project

If you encounter any problems with these processes, please let me know on the #inner-source channel.
