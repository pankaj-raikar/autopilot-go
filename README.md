# LinkedIn Autopilot

A Go-based LinkedIn automation tool with advanced anti-detection techniques.

## Features

- **8+ Anti-Detection Techniques**:

  - Bézier curve mouse movements
  - Realistic typing simulation with variable speed
  - Gaussian-distributed timing delays
  - Human-like scrolling patterns
  - Browser fingerprint masking
  - Natural hover patterns
  - Business hours scheduling
  - Rate limiting

- **Core Functionality**:
  - Profile search and parsing
  - Connection request automation
  - Message sending with templates
  - Session persistence
  - Checkpoint detection

## Installation

```bash
# Clone the repository
git clone https://github.com/pankajraikar/autopilot.git
cd autopilot

# Install dependencies
go mod tidy

# Build the binary
go build -o autopilot ./cmd/autopilot
```

## Configuration

1. Copy the sample config:

```bash
cp config.yaml.example config.yaml
```

2. Set your LinkedIn credentials as environment variables:

```bash
export LINKEDIN_EMAIL="<your-linkedin-email>"
export LINKEDIN_PASSWORD="<your-linkedin-password>"
```

Or add them to a `.env` file:

```
LINKEDIN_EMAIL=<your-linkedin-email>
LINKEDIN_PASSWORD=<your-linkedin-password>
```

⚠️ **IMPORTANT - Protect Your Credentials**:

- **NEVER commit real credentials** to version control (Git, GitHub, etc.)
- Add `.env` to your `.gitignore` immediately:
  ```bash
  echo ".env" >> .gitignore
  git rm --cached .env  # Remove if already committed
  ```
- Use environment variables from your shell, secrets manager, or CI/CD platform instead
- Create a `.env.example` file with placeholder values for documentation:
  ```
  LINKEDIN_EMAIL=<your-linkedin-email>
  LINKEDIN_PASSWORD=<your-linkedin-password>
  ```
- Keep `.env.example` in version control to show the required format
- Use a secrets manager (e.g., 1Password, LastPass, HashiCorp Vault) for production environments

## Usage

### Search for profiles

```bash
./autopilot -cmd search -keywords "software engineer" -max 20
```

### Send connection requests

```bash
./autopilot -cmd connect -max 10
```

### Send messages

```bash
./autopilot -cmd message
```

### Run in headless mode

```bash
./autopilot -headless -cmd search -keywords "developer"
```

### Enable debug logging

```bash
./autopilot -debug -cmd search -keywords "engineer"
```

## Workflow Diagram

```mermaid
graph LR
    A["🖥️ CLI Input<br/>cmd/keywords/max<br/>headless flags"]
    B["⚙️ Config Loader<br/>YAML + Env Vars<br/>Secrets Management"]
    C["🔒 Rate Limiter<br/>Business Hours<br/>Action Throttling"]
    D["🌐 Rod Browser<br/>Session Restore<br/>Chrome Control"]
    E["🛡️ Stealth Module<br/>Mouse/Typing<br/>Scroll/Hover/Timing"]
    F{{"🎯 Command Router<br/>search | connect<br/>| message"}}
    G["🔍 Search<br/>Apply Filters<br/>Parse Profiles"]
    H["🤝 Connect<br/>Send Requests<br/>Add Notes"]
    I["💬 Message<br/>Send Templates<br/>Track History"]
    J[["💾 Storage Layer<br/>SQLite DB<br/>Session JSON"]]
    K["☑️ LinkedIn UI<br/>Automation"]

    A --> B --> C --> D --> E --> F
    F --> G
    F --> H
    F --> I
    G --> J
    H --> J
    I --> J
    F -.-> K

    style A fill:#e1f5ff
    style B fill:#f3e5f5
    style C fill:#fff3e0
    style D fill:#e8f5e9
    style E fill:#fce4ec
    style F fill:#fff9c4
    style G fill:#e0f2f1
    style H fill:#f1f8e9
    style I fill:#ede7f6
    style J fill:#ffecb3
    style K fill:#c8e6c9
```

**Workflow Summary:**

1. **CLI Input** → Parse command flags and parameters
2. **Config Loading** → Read YAML config and load environment credentials
3. **Rate Limiter** → Check business hours, action limits, enforce delays
4. **Rod Browser** → Initialize Chromium session, restore or create new session
5. **Stealth Layer** → Apply all anti-detection techniques (mouse, typing, scroll, hover patterns, Gaussian delays)
6. **Command Router** → Direct to search, connect, or messaging path
7. **Feature Execution** → Execute specific operation with LinkedIn automation
8. **Storage** → Persist profiles, connections, messages to SQLite and session data
9. **Output** → Return results and update tracking status

## Command Line Options

| Option      | Description                       | Default       |
| ----------- | --------------------------------- | ------------- |
| `-config`   | Path to config file               | `config.yaml` |
| `-cmd`      | Command: search, connect, message | `search`      |
| `-keywords` | Search keywords                   | (empty)       |
| `-max`      | Maximum results to process        | `10`          |
| `-headless` | Run in headless mode              | `false`       |
| `-debug`    | Enable debug logging              | `false`       |

## Project Structure

```
autopilot/
├── cmd/autopilot/          # CLI entry point
├── config/                 # Configuration management
├── internal/
│   ├── auth/              # LinkedIn authentication
│   ├── browser/           # Browser automation
│   ├── connection/        # Connection requests
│   ├── messaging/         # Messaging functionality
│   ├── search/            # Profile search
│   ├── stealth/           # Anti-detection techniques
│   └── storage/           # SQLite persistence
├── pkg/logger/            # Structured logging
├── config.yaml            # Configuration file
└── README.md
```

## Anti-Detection Techniques

### 1. Bézier Curve Mouse Movement

Simulates natural mouse movement using cubic Bézier curves with random control points.

### 2. Natural Hover Patterns

Hovering over elements before interaction is a key indicator of human behavior. This technique simulates realistic hover patterns with varying durations and positions.

**Why it reduces detection**:

- Real users hover before clicking; automations typically don't
- Varied hover durations and offsets create unpredictable patterns
- Non-linear paths and gradual approaches mimic human indecision

**Implementation details**:

- Randomized hover offsets around element center: ±10–50px
- Variable hover durations: 200–1000ms
- Easing functions for smooth approach paths (ease-in-out patterns)
- Random micro-movements while hovering to simulate fidgeting
- Edge-case handling: skip hover if element is too small or off-screen

**Typical parameter values**:

```yaml
HoverOffsetRange: 25 # Max pixel offset from element center
HoverDurationMin: 200 # Minimum hover time (ms)
HoverDurationMax: 1000 # Maximum hover time (ms)
FidgetProbability: 0.3 # 30% chance of micro-movements during hover
```

### 3. Realistic Typing

- Variable typing speed (80-150ms per character)
- Occasional typos with backspace correction
- Human-like key press patterns

### 4. Gaussian Timing

Delays follow a Gaussian distribution for more natural timing patterns.

### 5. Human-like Scrolling

- Variable scroll speeds
- Pauses during scrolling
- Smooth scroll simulation

### 6. Browser Fingerprint Masking

- Removes webdriver detection
- Modifies navigator properties
- Randomizes canvas fingerprint

### 7. Business Hours Scheduling

Only operates during configured business hours to avoid suspicion.

### 8. Rate Limiting

- Hourly and daily limits
- Automatic waiting when limits reached
- Configurable thresholds

## Safety Considerations

⚠️ **CRITICAL WARNING**: Automating LinkedIn **violates their Terms of Service** and carries **severe legal and account consequences**:

- **Account Risk**: LinkedIn actively detects and permanently bans automated accounts. Bans are difficult to appeal and may affect your professional reputation.
- **Legal Risk**: Unauthorized automation may violate the Computer Fraud and Abuse Act (CFAA), LinkedIn's Terms of Service, and local data protection laws (GDPR, CCPA, etc.).
- **Liability**: You are solely responsible for legal consequences, including potential lawsuits from LinkedIn or affected users.

### Mandatory Safety Requirements

**Only use this tool on test or secondary accounts that you can afford to lose.** Never automate your primary LinkedIn account.

**Implement Automated Safeguards**:

- Detect checkpoint/verification/CAPTCHA challenges immediately and **automatically stop all automation**
- Stop automation on first sign of suspicious activity detection (rate limiting, IP blocks, unusual login alerts)
- Implement automated account monitoring and disable automation proactively
- Never ignore or attempt to bypass LinkedIn's security challenges

**Rate Limiting and Scheduling**:

- Use **very conservative rate limits**: ≤10 actions/hour, ≤50 actions/day
- **Enforce business-hours-only operation**: 9 AM–5 PM in the account's timezone
- Add random delays of 2–5 minutes between actions
- Never run for extended periods (max 2–4 hours per day)

**Monitoring and Compliance**:

- Monitor account activity and security alerts in real-time
- Immediately pause automation upon any unexpected behavior
- Review [LinkedIn's Official Automation Policy](https://www.linkedin.com/legal/professional-community-policies) and [Terms of Service](https://www.linkedin.com/legal/user-agreement) before any use
- Use official LinkedIn APIs where available instead of browser automation

**Your Responsibility**: By using this tool, you acknowledge that:

1. You understand the risks and legal consequences
2. You will use it only on disposable test accounts
3. You accept full liability for any account bans, legal action, or damages

## Documentation

Detailed guides and implementation details for the LinkedIn automation framework:

### Go + Rod Package Guide

- [Real Account Context & Integration](docs/demo-code/real-account-context-integration.md) - Integration details for Pankaj Raikar's account.
- [Project Setup & Initialization](docs/demo-code/project-setup.md) - Initializing the Go project and structure.
- [Configuration & Selectors](docs/demo-code/configuration-selectors.md) - Environment variables and CSS/XPath selectors.
- [Browser & Session Management](docs/demo-code/browser-management.md) - Handling browser instances and LinkedIn authentication.
- [Core LinkedIn Functions](docs/demo-code/core-linkedin-functions.md) - Search, Connect, Messaging, and Profile extraction logic.
- [Complete Utilities](docs/demo-code/complete-utilities.md) - Retry logic, logging, rate limiting, and wait helpers.
- [Models & Data Types](docs/demo-code/models-data-types.md) - Struct definitions for the automation framework.
- [Main Application](docs/demo-code/main-application.md) - The complete `main.go` implementation.

### SaaS Deep Dive

- [LinkedIn Messaging Deep Dive](docs/demo-code/messaging-deep-dive.md) - Advanced DOM analysis and messaging service for SaaS.

## License

MIT License
