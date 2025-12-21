<div align="center">

<img src="assets/logo.png" alt="logo" width="120" />

# LinkedIn Autopilot

**Advanced LinkedIn Automation Tool with Enterprise-Grade Anti-Detection**

[![Go Report Card](https://goreportcard.com/badge/github.com/pankajraikar/autopilot)](https://goreportcard.com/report/github.com/pankajraikar/autopilot)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/sqlite-%2307405e.svg?style=for-the-badge&logo=sqlite&logoColor=white)
![Rod](https://img.shields.io/badge/Rod-Browser_Automation-purple?style=for-the-badge)

<br/>

[Features](#features) • [Installation & Configuration](#installation) • [Usage](#usage) • [Architecture](#architecture) • [Safety](#safety)

</div>

---

## 📖 Overview

**LinkedIn Autopilot** is a sophisticated automation tool built with **Go** and **Rod**, designed to perform LinkedIn actions while mimicking human behavior to avoid detection. It leverages advanced techniques like Bézier curve mouse movements, Gaussian-distributed delays, and browser fingerprint masking to ensure safe and reliable operation.

## <a id="features"></a>✨ Features

### 🛡️ Advanced Anti-Detection

- **Bézier Curve Mouse**: Simulates natural human mouse paths.
- **Realistic Typing**: Variable speeds with typos/corrections.
- **Gaussian Timing**: Natural delay distribution.
- **Human-like Scrolling**: Variable speeds and pauses.
- **Fingerprint Masking**: Removes WebDriver traces.
- **Natural Hover**: Realistic element inspection.

### 🚀 Core Capabilities

- **Smart Search**: Automated profile search & parsing.
- **Auto-Connect**: Personalized connection requests.
- **Messaging System**: Template-based with history.
- **Session Management**: Persistent sessions.
- **Checkpoint Detection**: Auto-stop on challenges.
- **Business Hours**: Operates only during working hours.

## <a id="installation"></a>🛠️ Installation & Configuration

<details>
<summary><b>1. Installation</b></summary>

```bash
# Clone the repository
git clone https://github.com/pankajraikar/autopilot.git
cd autopilot

# Install dependencies
go mod tidy

# Build the binary
go build -o autopilot ./cmd/autopilot
```

</details>

<details>
<summary><b>2. Configuration</b></summary>

1. **Initialize Config**:

   ```bash
   cp config.yaml.example config.yaml
   ```

2. **Set Credentials** (Choose one):

   **Option A: Environment Variables**

   ```bash
   export LINKEDIN_EMAIL="your-email@example.com"
   export LINKEDIN_PASSWORD="your-secure-password"
   ```

   **Option B: .env File**

   ```env
   LINKEDIN_EMAIL=your-email@example.com
   LINKEDIN_PASSWORD=your-secure-password
   ```

   </details>

## <a id="usage"></a>🚀 Usage Guide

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

#### 3. 💬 Messaging (`message`)

Send messages to your connections.

**Basic Usage:**

```bash
./autopilot -cmd message
```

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

## <a id="architecture"></a>🏗️ Architecture

```mermaid
graph LR
    A[CLI Input] --> B[Config & Auth]
    B --> C[Rate Limiter]
    C --> D[Rod Browser]
    D --> E[Stealth Layer]
    E --> F{Command Router}

    F --> G[Search]
    F --> H[Connect]
    F --> I[Message]

    G --> J[(Storage)]
    H --> J
    I --> J

    style A fill:#2d3748,stroke:#63b3ed,stroke-width:2px
    style B fill:#4a5568,stroke:#9f7aea,stroke-width:2px
    style C fill:#553c9a,stroke:#ed8936,stroke-width:2px
    style D fill:#2f855a,stroke:#48bb78,stroke-width:2px
    style E fill:#742a2a,stroke:#fc8181,stroke-width:2px
    style F fill:#744210,stroke:#f6ad55,stroke-width:2px
    style J fill:#2c5282,stroke:#4299e1,stroke-width:2px
```

## 📂 Project Structure

```
autopilot/
├── cmd/        # Entry points
├── config/     # Configuration
├── internal/   # Private application code
│   ├── auth/       # Authentication
│   ├── browser/    # Rod wrapper
│   ├── connection/ # Connect logic
│   ├── messaging/  # Messaging logic
│   ├── search/     # Search logic
│   ├── stealth/    # Anti-detection
│   └── storage/    # Database
└── pkg/        # Library code
```

## <a id="safety"></a>⚠️ Safety & Best Practices

<table>
<tr>
<th>⛔ Risks</th>
<th>✅ Best Practices</th>
</tr>
<tr>
<td>
Automating LinkedIn violates ToS.<br>
High risk of account restriction.<br>
<b>Use at your own risk.</b>
</td>
<td>
<ul>
<li>Limit to <b>50 actions/day</b></li>
<li>Run during <b>Business Hours</b> (9-5)</li>
<li>Use <b>Secondary Accounts</b> only</li>
<li>Monitor for <b>Checkpoints</b></li>
</ul>
</td>
</tr>
</table>

## 📚 Documentation

- [Real Account Integration](docs/demo-code/real-account-context-integration.md)
- [Project Setup](docs/demo-code/project-setup.md)
- [Configuration Guide](docs/demo-code/configuration-selectors.md)
- [Browser Management](docs/demo-code/browser-management.md)
- [Core Functions](docs/demo-code/core-linkedin-functions.md)
- [Messaging Deep Dive](docs/demo-code/messaging-deep-dive.md)

---

<div align="center">
  <sub>Built with ❤️ by <a href="https://github.com/pankajraikar">Pankaj Raikar</a></sub>
</div>
