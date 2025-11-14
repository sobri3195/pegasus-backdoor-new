# Contributing to Pegasus Remote Administration Tool

Thank you for your interest in contributing to Pegasus! This document provides guidelines for contributing to the project.

## Code of Conduct

### Our Pledge

We are committed to providing a welcoming and inspiring community for all. Please be respectful and constructive in all interactions.

### Our Standards

**Positive behavior includes:**
- Using welcoming and inclusive language
- Being respectful of differing viewpoints
- Gracefully accepting constructive criticism
- Focusing on what is best for the community
- Showing empathy towards other community members

**Unacceptable behavior includes:**
- Harassment, trolling, or derogatory comments
- Publishing others' private information
- Inappropriate use of security vulnerabilities
- Other conduct which could reasonably be considered inappropriate

## How to Contribute

### Reporting Bugs

**Before submitting a bug report:**
1. Check the existing issues to avoid duplicates
2. Collect information about the bug:
   - Steps to reproduce
   - Expected vs actual behavior
   - Version information
   - Log files (sanitize sensitive data)
   - Screenshots if applicable

**Submit bug report:**
```markdown
**Description:**
Clear description of the bug

**Steps to Reproduce:**
1. Step one
2. Step two
3. Step three

**Expected Behavior:**
What should happen

**Actual Behavior:**
What actually happens

**Environment:**
- OS: [e.g., Windows 11, Ubuntu 22.04]
- Version: [e.g., 1.0.0]
- Browser: [if applicable]

**Logs:**
```
[Paste relevant logs]
```

**Additional Context:**
Any other relevant information
```

### Suggesting Features

**Before suggesting a feature:**
1. Check if it's already suggested or implemented
2. Ensure it aligns with project goals
3. Consider security and privacy implications

**Feature request template:**
```markdown
**Feature Description:**
Clear description of the proposed feature

**Use Case:**
Who would benefit and how?

**Proposed Implementation:**
High-level implementation approach

**Security Considerations:**
Any security implications?

**Privacy Considerations:**
Any privacy implications?

**Alternatives Considered:**
Other approaches you've considered
```

### Pull Requests

**Process:**
1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Write or update tests
5. Update documentation
6. Commit with clear messages
7. Push to your fork
8. Open a pull request

**Pull Request Guidelines:**

```markdown
**Description:**
What does this PR do?

**Related Issues:**
Fixes #123

**Changes Made:**
- Changed X to Y
- Added feature Z
- Fixed bug W

**Testing:**
- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Manual testing completed
- [ ] Security review done

**Documentation:**
- [ ] Code comments added
- [ ] Documentation updated
- [ ] CHANGELOG updated

**Checklist:**
- [ ] Code follows style guide
- [ ] No security vulnerabilities introduced
- [ ] Privacy considerations addressed
- [ ] Backward compatibility maintained
```

## Development Setup

### Prerequisites

- Python 3.9+
- Go 1.21+
- Node.js 16+
- PostgreSQL 12+
- Redis 6+

### Setup Steps

```bash
# Clone repository
git clone https://github.com/your-org/pegasus-admin.git
cd pegasus-admin

# Server setup
cd server
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt
pip install -r requirements-dev.txt

# Agent setup
cd ../agent
go mod download

# Dashboard setup
cd ../dashboard
npm install

# Run tests
cd ../server && pytest
cd ../agent && go test ./...
cd ../dashboard && npm test
```

### Running Locally

```bash
# Terminal 1 - Database
docker-compose up postgres redis

# Terminal 2 - Server
cd server
python server.py

# Terminal 3 - Agent (test mode)
cd agent
go run main.go --config test_config.yaml

# Terminal 4 - Dashboard
cd dashboard
npm run dev
```

## Coding Standards

### Python (Server)

**Style Guide:** PEP 8

```python
# Use type hints
def calculate_hash(data: bytes) -> str:
    """Calculate SHA-256 hash of data."""
    import hashlib
    return hashlib.sha256(data).hexdigest()

# Use docstrings
class UserManager:
    """
    Manages user accounts and authentication.
    
    Attributes:
        db: Database connection
        cache: Redis cache
    """
    
    def __init__(self, db, cache):
        self.db = db
        self.cache = cache

# Use logging, not print
import structlog
logger = structlog.get_logger()
logger.info("User logged in", user_id=user.id)
```

**Tools:**
```bash
# Format code
black server/

# Lint
flake8 server/

# Type check
mypy server/

# Test
pytest server/tests/
```

### Go (Agent)

**Style Guide:** Effective Go

```go
// Use clear function names and documentation
// VerifyConsent checks if user has granted consent
func VerifyConsent() (bool, error) {
    // Implementation
}

// Use structured logging
log.Printf("Agent started, version=%s, agent_id=%s", 
    version, agentID)

// Handle errors explicitly
file, err := os.Open(path)
if err != nil {
    return fmt.Errorf("failed to open file: %w", err)
}
defer file.Close()
```

**Tools:**
```bash
# Format code
go fmt ./...

# Lint
golint ./...

# Vet
go vet ./...

# Test
go test -v ./...
```

### JavaScript (Dashboard)

**Style Guide:** Airbnb JavaScript Style Guide

```javascript
// Use const/let, not var
const apiUrl = 'https://api.example.com';
let sessionToken = null;

// Use async/await
async function fetchAgents() {
  try {
    const response = await fetch(`${apiUrl}/agents`);
    const data = await response.json();
    return data;
  } catch (error) {
    console.error('Failed to fetch agents:', error);
    throw error;
  }
}

// Use JSDoc
/**
 * Connect to an agent
 * @param {string} agentId - The agent ID
 * @param {string} reason - Reason for connection
 * @returns {Promise<Session>} The session object
 */
async function connectToAgent(agentId, reason) {
  // Implementation
}
```

**Tools:**
```bash
# Lint
npm run lint

# Format
npm run format

# Test
npm test
```

## Security Guidelines

### Security-First Development

1. **Never commit secrets:**
   - Use environment variables
   - Add sensitive files to .gitignore
   - Use secret management tools

2. **Input validation:**
   - Validate all user input
   - Sanitize before use
   - Use parameterized queries

3. **Authentication:**
   - Always use MFA
   - Implement rate limiting
   - Log all auth attempts

4. **Encryption:**
   - Use TLS 1.3 for transport
   - Use AES-256 for data at rest
   - Never roll your own crypto

5. **Audit logging:**
   - Log all security-relevant events
   - Include user, action, timestamp
   - Protect logs from tampering

### Security Review Checklist

Before submitting PR:
- [ ] No hardcoded credentials
- [ ] Input validation implemented
- [ ] SQL injection prevented
- [ ] XSS prevention in place
- [ ] CSRF tokens used
- [ ] Rate limiting applied
- [ ] Audit logging added
- [ ] Encryption used where needed
- [ ] Dependencies up to date
- [ ] Security tests written

## Testing

### Test Coverage Requirements

- Server: 80% minimum
- Agent: 70% minimum
- Dashboard: 70% minimum

### Writing Tests

**Unit Tests (Python):**
```python
def test_mfa_verification():
    """Test MFA token verification."""
    mfa = MFAManager()
    secret = "JBSWY3DPEHPK3PXP"
    
    # Generate valid token
    totp = pyotp.TOTP(secret)
    token = totp.now()
    
    # Verify
    assert mfa.verify_totp(secret, token, "testuser") is True
    
    # Invalid token
    assert mfa.verify_totp(secret, "000000", "testuser") is False
```

**Integration Tests (Go):**
```go
func TestAgentConnection(t *testing.T) {
    // Setup
    server := startTestServer()
    defer server.Close()
    
    agent := NewAgent(testConfig)
    
    // Test
    err := agent.Connect()
    if err != nil {
        t.Errorf("Connection failed: %v", err)
    }
    
    // Verify
    if !agent.IsConnected() {
        t.Error("Agent should be connected")
    }
}
```

**End-to-End Tests (JavaScript):**
```javascript
describe('Login Flow', () => {
  it('should login with MFA', async () => {
    // Navigate to login
    await page.goto('http://localhost:3000/login');
    
    // Enter credentials
    await page.type('#username', 'testuser');
    await page.type('#password', 'testpass');
    await page.click('#login-button');
    
    // Enter MFA token
    await page.waitForSelector('#mfa-input');
    await page.type('#mfa-input', '123456');
    await page.click('#verify-button');
    
    // Verify dashboard loaded
    await page.waitForSelector('#dashboard');
    expect(await page.title()).toBe('Dashboard');
  });
});
```

## Documentation

### Documentation Requirements

All contributions must include:
- Code comments for complex logic
- Docstrings for public functions/classes
- README updates if needed
- API documentation updates
- User guide updates (if user-facing)

### Documentation Style

**Code Comments:**
```python
# Good: Explain why, not what
# Cache result to avoid repeated expensive database queries
cached_result = cache.get(key)

# Bad: Stating the obvious
# Get value from cache
cached_result = cache.get(key)
```

**API Documentation:**
```yaml
/api/v1/agents/{agent_id}/connect:
  post:
    summary: Connect to an agent
    description: |
      Requests a connection to the specified agent.
      Requires user consent and active session.
    parameters:
      - name: agent_id
        in: path
        required: true
        schema:
          type: string
    requestBody:
      required: true
      content:
        application/json:
          schema:
            type: object
            properties:
              reason:
                type: string
                description: Reason for connection
              duration:
                type: integer
                description: Requested duration in minutes
    responses:
      '200':
        description: Connection request accepted
      '403':
        description: User denied access
      '404':
        description: Agent not found
```

## Release Process

### Version Numbering

We use Semantic Versioning (SemVer):
- MAJOR.MINOR.PATCH
- MAJOR: Breaking changes
- MINOR: New features (backward compatible)
- PATCH: Bug fixes

### Release Checklist

- [ ] All tests passing
- [ ] Documentation updated
- [ ] CHANGELOG updated
- [ ] Version bumped
- [ ] Security review completed
- [ ] Migration guide (if breaking changes)
- [ ] Release notes written
- [ ] Tagged in git
- [ ] Deployed to staging
- [ ] Smoke tests passed
- [ ] Deployed to production
- [ ] Announced to users

## Community

### Getting Help

- **Documentation:** https://docs.pegasus-admin.example.com
- **Forum:** https://forum.pegasus-admin.example.com
- **Chat:** https://chat.pegasus-admin.example.com
- **Email:** dev@pegasus-admin.example.com

### Contributing to Documentation

Documentation is as important as code!

```bash
# Edit documentation
cd docs/
nano USAGE.md

# Preview changes
mkdocs serve

# Submit PR
git commit -m "docs: Update usage guide"
```

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

## Recognition

Contributors will be recognized in:
- CONTRIBUTORS.md file
- Release notes
- Project website

Thank you for contributing to Pegasus!
