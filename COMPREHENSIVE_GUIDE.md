# 🚀 LinkedIn Autopilot - Complete Setup & Usage Guide

A sophisticated Go-based LinkedIn automation tool with advanced anti-detection techniques, designed for professional networking automation.

## 📋 Table of Contents

- [Features](#-features)
- [Quick Start](#-quick-start)
- [Installation](#-installation)
- [Configuration](#-configuration)
- [Usage Guide](#-usage-guide)
- [Available Commands](#-available-commands)
- [Advanced Features](#-advanced-features)
- [Anti-Detection Techniques](#-anti-detection-techniques)
- [Troubleshooting](#-troubleshooting)
- [Workflow Diagram](#-workflow-diagram)
- [Architecture](#-architecture)
- [Contributing](#-contributing)

---

## ✨ Features

### 🤖 Core Automation Features

- **Profile Search**: Advanced LinkedIn people search with filters
- **Connection Requests**: Automated connection requests with personalized notes
- **Messaging**: Send follow-up messages to connections
- **Session Management**: Persistent browser sessions across runs
- **Rate Limiting**: Intelligent rate limiting to avoid detection

### 🛡️ Anti-Detection Techniques (8+ Methods)

- **Bézier Curve Mouse Movements**: Human-like cursor movements
- **Realistic Typing Simulation**: Variable typing speed with occasional typos
- **Gaussian-Distributed Delays**: Natural timing between actions
- **Human-like Scrolling**: Smooth, natural page scrolling
- **Browser Fingerprint Masking**: Spoof browser fingerprints
- **Natural Hover Patterns**: Realistic mouse hovering before clicks
- **Business Hours Scheduling**: Operate during normal business hours
- **Smart Rate Limiting**: Adaptive delays based on LinkedIn's behavior

### 📊 Data Management

- **SQLite Storage**: Persistent data storage for profiles and interactions
- **Connection Tracking**: Track sent requests and their status
- **Message History**: Store all sent messages
- **Session Persistence**: Save and restore browser sessions

---

## 🚀 Quick Start

```bash
# 1. Clone and setup
git clone https://github.com/pankajraikar/autopilot.git
cd autopilot

# 2. Install dependencies
go mod tidy

# 3. Build the binary
go build -o autopilot ./cmd/autopilot

# 4. Configure (see Configuration section below)
cp configs/config.example.yaml config.yaml

# 5. Set credentials
export LINKEDIN_EMAIL="your-email@example.com"
export LINKEDIN_PASSWORD="your-password"

# 6. Run your first search
./autopilot -cmd search -keywords "software engineer" -max 5
```

---

## 📦 Installation

### Prerequisites

- **Go 1.23+**: [Download from golang.org](https://golang.org/dl/)
- **Chrome/Chromium**: Required for browser automation

### Step-by-Step Installation

1. **Clone the repository**

   ```bash
   git clone https://github.com/pankajraikar/autopilot.git
   cd autopilot
   ```

2. **Install Go dependencies**

   ```bash
   go mod tidy
   ```

3. **Build the application**

   ```bash
   go build -o autopilot ./cmd/autopilot
   ```

4. **Verify installation**
   ```bash
   ./autopilot --help
   ```

### Docker Installation (Alternative)

```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o autopilot ./cmd/autopilot

FROM alpine:latest
RUN apk --no-cache add ca-certificates chromium
WORKDIR /root/
COPY --from=builder /app/autopilot .
CMD ["./autopilot"]
```

---

## ⚙️ Configuration

### 1. Basic Configuration

Copy the example configuration:

```bash
cp configs/config.example.yaml config.yaml
```

### 2. LinkedIn Credentials

**⚠️ SECURITY WARNING**: Never commit real credentials to version control!

**Option A: Environment Variables (Recommended)**

```bash
export LINKEDIN_EMAIL="your-email@example.com"
export LINKEDIN_PASSWORD="your-password"
```

**Option B: .env File**

```bash
# Create .env file
echo "LINKEDIN_EMAIL=your-email@example.com" > .env
echo "LINKEDIN_PASSWORD=your-password" >> .env

# Make sure .env is in .gitignore
echo ".env" >> .gitignore
```

**Option C: Config File (Not Recommended for Production)**

```yaml
linkedin:
  email: "your-email@example.com"
  password: "your-password"
```

### 3. Configuration Options

#### LinkedIn Settings

```yaml
linkedin:
  email: "your-email@example.com"
  password: "your-password"
  headless: false # Set to true for headless mode
```

#### Stealth Settings

```yaml
stealth:
  min_delay: 1000 # Minimum delay between actions (ms)
  max_delay: 3000 # Maximum delay between actions (ms)
  typing_speed_min: 80 # Minimum typing speed (ms per character)
  typing_speed_max: 150 # Maximum typing speed (ms per character)
  typo_probability: 0.02 # Probability of making typos (0.0-1.0)
  mouse_speed: 2.0 # Mouse movement speed multiplier
  scroll_speed: 1.5 # Scrolling speed multiplier
```

#### Rate Limiting

```yaml
rate_limits:
  daily_connection_limit: 25 # Max connections per day
  weekly_connection_limit: 100 # Max connections per week
  daily_message_limit: 10 # Max messages per day
  min_delay_between_actions: 30 # Minimum delay between actions (seconds)
  max_delay_between_actions: 120 # Maximum delay between actions (seconds)
```

#### Scheduling

```yaml
schedule:
  business_hours_start: 9 # Start hour (0-23)
  business_hours_end: 18 # End hour (0-23)
  timezone: "America/New_York" # IANA timezone
  take_breaks: true # Take random breaks
  break_interval_minutes: 60 # Break every N minutes
  break_duration_minutes: 5 # Break duration in minutes
```

---

## 🎯 Usage Guide

### Command Line Interface

The tool uses a simple command-line interface with flags:

```bash
./autopilot [flags]
```

**Common Flags:**

- `-cmd`: Command to run (`search`, `connect`, `message`)
- `-keywords`: Search keywords for profile search
- `-max`: Maximum number of results to process
- `-config`: Path to config file (default: `config.yaml`)
- `-headless`: Run in headless mode
- `-debug`: Enable debug logging

### Available Commands

#### 1. 🔍 Profile Search (`search`)

Search for LinkedIn profiles based on keywords, location, company, etc.

**Basic Search:**

```bash
./autopilot -cmd search -keywords "software engineer" -max 10
```

**Advanced Search Examples:**

```bash
# Search with location filter
./autopilot -cmd search -keywords "data scientist" -max 20

# Search for specific company
./autopilot -cmd search -keywords "product manager" -max 15

# Run in headless mode with debug logging
./autopilot -cmd search -keywords "marketing manager" -max 5 -headless -debug
```

**What it does:**

- Navigates to LinkedIn search page
- Applies search filters
- Extracts profile information (name, headline, location, company)
- Saves profiles to SQLite database
- Handles pagination automatically

#### 2. 🤝 Connection Requests (`connect`)

Send connection requests to profiles in your database.

**Basic Usage:**

```bash
./autopilot -cmd connect -max 5
```

**Advanced Usage:**

```bash
# Send connections with custom limits
./autopilot -cmd connect -max 10

# Run in headless mode
./autopilot -cmd connect -max 3 -headless
```

**What it does:**

- Loads profiles from database that haven't received connection requests
- Navigates to each profile's connection page
- Sends connection requests (with or without personalized notes)
- Tracks request status and rate limits
- Updates database with connection status

#### 3. 💬 Messaging (`message`)

Send messages to your connections.

**Basic Usage:**

```bash
./autopilot -cmd message
```

**What it does:**

- Loads connections from database
- Sends templated messages to connections
- Tracks message history
- Respects rate limits

### Workflow Examples

#### Complete Automation Workflow

1. **Search for profiles:**

   ```bash
   ./autopilot -cmd search -keywords "software engineer san francisco" -max 50
   ```

2. **Send connection requests:**

   ```bash
   ./autopilot -cmd connect -max 10
   ```

3. **Send follow-up messages (after connections are accepted):**
   ```bash
   ./autopilot -cmd message
   ```

#### Daily Automation Script

Create a script for daily automation:

```bash
#!/bin/bash
# daily-automation.sh

echo "Starting LinkedIn automation..."

# Search for new profiles
./autopilot -cmd search -keywords "product manager" -max 20

# Send connection requests (respecting daily limits)
./autopilot -cmd connect -max 5

# Send follow-up messages
./autopilot -cmd message

echo "Automation complete!"
```

Make it executable and schedule with cron:

```bash
chmod +x daily-automation.sh
# Add to crontab for daily execution at 10 AM
# crontab -e
# 0 10 * * * /path/to/autopilot/daily-automation.sh
```

---

## 🔧 Advanced Features

### Session Management

The tool automatically saves and restores browser sessions:

- **Session Storage**: Sessions are saved to `data/session.json`
- **Automatic Restoration**: On startup, attempts to load existing session
- **Checkpoint Detection**: Detects LinkedIn security checkpoints

### Rate Limiting & Safety

- **Multi-level Rate Limiting**: Per hour, per day, per week limits
- **Adaptive Delays**: Increases delays if LinkedIn shows unusual behavior
- **Business Hours**: Only operates during configured business hours
- **Break Simulation**: Takes random breaks to mimic human behavior

### Database Schema

The tool uses SQLite for data persistence:

```sql
-- Profiles table
CREATE TABLE profiles (
    id INTEGER PRIMARY KEY,
    linkedin_id TEXT,
    linkedin_url TEXT,
    name TEXT,
    headline TEXT,
    company TEXT,
    location TEXT,
    connection_sent BOOLEAN DEFAULT FALSE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Connection requests table
CREATE TABLE connection_requests (
    id INTEGER PRIMARY KEY,
    profile_id TEXT,
    status TEXT, -- 'pending', 'accepted', 'declined'
    has_note BOOLEAN,
    note_content TEXT,
    sent_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Messages table
CREATE TABLE messages (
    id INTEGER PRIMARY KEY,
    profile_id TEXT,
    direction TEXT, -- 'inbound', 'outbound'
    content TEXT,
    sent_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Message Templates

Configure personalized message templates in your config:

```yaml
messaging:
  templates:
    introduction: |
      Hi {{firstName}}, I came across your profile and I'm impressed by your work at {{company}}.
      I'd love to connect and learn more about your experience in {{industry}}.

    follow_up: |
      Thanks for connecting, {{firstName}}! I'm always interested in expanding my professional network.
      How did you get started in your current role at {{company}}?
```

---

## 🛡️ Anti-Detection Techniques

### 1. **Mouse Movement Simulation**

- Uses Bézier curves for natural cursor movement
- Variable speed and acceleration
- Random micro-movements

### 2. **Typing Simulation**

- Realistic typing speed (80-150ms per character)
- Occasional typos that get corrected
- Natural pauses between words

### 3. **Timing Control**

- Gaussian distribution for delays
- Context-aware timing (faster for familiar actions)
- Random jitter to avoid patterns

### 4. **Browser Fingerprinting**

- Randomized user agent strings
- Spoofed screen resolution
- Modified navigator properties

### 5. **Behavioral Patterns**

- Natural scrolling with momentum
- Hover before clicking
- Business hours operation
- Random break taking

---

## 🔍 Troubleshooting

### Common Issues

#### 1. **Login Issues**

```
Error: Login failed
```

**Solutions:**

- Verify credentials are correct
- Check if 2FA is enabled (manual login required)
- Try running in non-headless mode first
- Clear browser data: `rm -rf data/session.json`

#### 2. **Rate Limiting**

```
Error: Rate limit exceeded
```

**Solutions:**

- Reduce daily/weekly limits in config
- Increase delays between actions
- Check LinkedIn's rate limiting status

#### 3. **Element Not Found**

```
Error: Connect button not found
```

**Solutions:**

- LinkedIn may have updated their UI
- Try running in non-headless mode to debug
- Check if profile is already connected
- Verify you're logged in correctly

#### 4. **Database Issues**

```
Error: Failed to initialize storage
```

**Solutions:**

- Check database file permissions
- Ensure SQLite3 is installed
- Try deleting the database file to recreate it

### Debug Mode

Enable debug logging for troubleshooting:

```bash
./autopilot -cmd search -keywords "test" -debug
```

### Manual Testing

Run in non-headless mode to see what's happening:

```bash
./autopilot -cmd search -keywords "test" -headless=false
```

### Logs and Monitoring

Check logs for detailed error information:

- Default log level: `info`
- Debug mode: `debug`
- Logs include timestamps, error details, and operation status

---

## 🧭 Workflow Diagram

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

**Detailed Workflow Steps:**

1. **CLI Input** → Accept command flags (`-cmd`, `-keywords`, `-max`, `-headless`, `-debug`)
2. **Config Loader** → Read `config.yaml`, load LinkedIn credentials from environment variables
3. **Rate Limiter** → Enforce business hours (9 AM–5 PM), check daily/weekly action limits, apply intelligent delays
4. **Rod Browser** → Initialize Chromium browser session, restore persisted session from `data/session.json`, or start fresh
5. **Stealth Layer** → Apply 8+ anti-detection techniques:
   - Bézier curve mouse movements
   - Realistic typing with typos and corrections
   - Gaussian-distributed action delays
   - Natural scrolling patterns
   - Hover before clicking
   - Browser fingerprint masking
   - Random break taking
   - Business hours scheduling
6. **Command Router** → Route to feature path based on `-cmd` flag:
   - `search` → Profile discovery and scraping
   - `connect` → Connection request sending
   - `message` → Message template sending
7. **Feature Execution** → Execute specific LinkedIn automation operations
8. **Storage Layer** → Persist data to SQLite (`profiles`, `connection_requests`, `messages` tables) and restore session for next run
9. **LinkedIn UI** → Actual browser automation and interaction with LinkedIn website

---

## 🏗️ Architecture

### Project Structure

```
autopilot/
├── cmd/autopilot/          # Main application entry point
├── config/                 # Configuration management
├── internal/
│   ├── auth/              # Authentication & session management
│   ├── browser/           # Browser automation
│   ├── connection/        # Connection request logic
│   ├── messaging/         # Message sending
│   ├── search/            # Profile search & parsing
│   ├── stealth/           # Anti-detection techniques
│   └── storage/           # Data persistence
├── pkg/
│   └── logger/            # Logging utilities
├── configs/               # Configuration files
├── data/                  # Database and session files
└── docs/                  # Documentation
```

### Key Components

#### Browser Layer (`internal/browser/`)

- Chrome/Chromium automation using go-rod
- Page management and navigation
- Element interaction

#### Stealth Layer (`internal/stealth/`)

- Anti-detection techniques
- Human behavior simulation
- Timing and scheduling

#### Feature Layers

- **Search**: Profile discovery and parsing
- **Connection**: Request sending with rate limiting
- **Messaging**: Template-based message sending

#### Data Layer (`internal/storage/`)

- SQLite database operations
- Profile and interaction tracking
- Session persistence

---

## 🤝 Contributing

### Development Setup

1. **Fork and clone:**

   ```bash
   git clone https://github.com/yourusername/autopilot.git
   cd autopilot
   ```

2. **Set up development environment:**

   ```bash
   go mod tidy
   go build ./cmd/autopilot
   ```

3. **Run tests:**
   ```bash
   go test ./...
   ```

### Code Style

- Follow standard Go conventions
- Use `gofmt` for formatting
- Add comments for exported functions
- Include unit tests for new features

### Adding New Features

1. **Create feature branch:**

   ```bash
   git checkout -b feature/new-feature
   ```

2. **Implement feature:**

   - Add code in appropriate internal package
   - Update configuration if needed
   - Add tests

3. **Update documentation:**

   - Update this README
   - Add code comments
   - Update config examples

4. **Submit PR:**
   ```bash
   git push origin feature/new-feature
   # Create pull request on GitHub
   ```

### Reporting Issues

When reporting bugs, please include:

- Go version (`go version`)
- Operating system
- Full command used
- Complete error output
- Steps to reproduce
- LinkedIn account type (free/premium)

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## ⚠️ Disclaimer

This tool is for educational and professional networking purposes only. Users are responsible for complying with LinkedIn's Terms of Service and applicable laws. The authors are not responsible for any misuse of this software.

---

## 📞 Support

- **Issues**: [GitHub Issues](https://github.com/pankajraikar/autopilot/issues)
- **Discussions**: [GitHub Discussions](https://github.com/pankajraikar/autopilot/discussions)
- **Documentation**: [Wiki](https://github.com/pankajraikar/autopilot/wiki)

---

_Built with ❤️ for professional networking automation_</content>
<parameter name="filePath">/Users/pankajraikar/Desktop/projects/github/autopilot/COMPREHENSIVE_GUIDE.md
