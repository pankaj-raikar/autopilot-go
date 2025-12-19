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
export LINKEDIN_EMAIL="your-email@example.com"
export LINKEDIN_PASSWORD="your-password"
```

Or add them to a `.env` file:

```
LINKEDIN_EMAIL=your-email@example.com
LINKEDIN_PASSWORD=your-password
```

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

### 2. Realistic Typing

- Variable typing speed (80-150ms per character)
- Occasional typos with backspace correction
- Human-like key press patterns

### 3. Gaussian Timing

Delays follow a Gaussian distribution for more natural timing patterns.

### 4. Human-like Scrolling

- Variable scroll speeds
- Pauses during scrolling
- Smooth scroll simulation

### 5. Browser Fingerprint Masking

- Removes webdriver detection
- Modifies navigator properties
- Randomizes canvas fingerprint

### 6. Business Hours Scheduling

Only operates during configured business hours to avoid suspicion.

### 7. Rate Limiting

- Hourly and daily limits
- Automatic waiting when limits reached
- Configurable thresholds

## Safety Considerations

⚠️ **Warning**: Automating LinkedIn may violate their Terms of Service. Use at your own risk.

- Always use conservative rate limits
- Enable business hours scheduling
- Monitor for checkpoint/verification requests
- Don't run 24/7

## License

MIT License
