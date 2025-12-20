#!/bin/bash

# LinkedIn Autopilot - Quick Start Script
# This script helps you get started with LinkedIn automation

set -e

echo "🚀 LinkedIn Autopilot - Quick Start Setup"
echo "=========================================="

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.23+ first."
    echo "   Download from: https://golang.org/dl/"
    exit 1
fi

echo "✅ Go is installed: $(go version)"

# Check if we're in the right directory
if [ ! -f "go.mod" ] || [ ! -f "cmd/autopilot/main.go" ]; then
    echo "❌ Please run this script from the autopilot project root directory"
    exit 1
fi

echo "✅ In autopilot project directory"

# Install dependencies
echo "📦 Installing Go dependencies..."
go mod tidy

# Build the binary
echo "🔨 Building autopilot binary..."
go build -o autopilot ./cmd/autopilot

echo "✅ Build complete"

# Check for config file
if [ ! -f "config.yaml" ]; then
    echo "⚙️  Setting up configuration..."
    if [ -f "configs/config.example.yaml" ]; then
        cp configs/config.example.yaml config.yaml
        echo "✅ Created config.yaml from example"
    else
        echo "⚠️  config.example.yaml not found. Please create config.yaml manually"
    fi
else
    echo "✅ config.yaml already exists"
fi

# Check for credentials
echo ""
echo "🔐 LinkedIn Credentials Setup"
echo "=============================="

if [ -z "$LINKEDIN_EMAIL" ] || [ -z "$LINKEDIN_PASSWORD" ]; then
    echo "⚠️  LinkedIn credentials not found in environment variables"
    echo ""
    echo "Please set your credentials using one of these methods:"
    echo ""
    echo "Method 1 - Environment Variables:"
    echo "  export LINKEDIN_EMAIL='your-email@example.com'"
    echo "  export LINKEDIN_PASSWORD='your-password'"
    echo ""
    echo "Method 2 - .env file:"
    echo "  echo 'LINKEDIN_EMAIL=your-email@example.com' > .env"
    echo "  echo 'LINKEDIN_PASSWORD=your-password' >> .env"
    echo ""
    read -p "Do you want to set credentials now? (y/n): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        read -p "LinkedIn Email: " email
        read -s -p "LinkedIn Password: " password
        echo ""
        echo "LINKEDIN_EMAIL='$email'" > .env
        echo "LINKEDIN_PASSWORD='$password'" >> .env
        echo "✅ Credentials saved to .env file"
    fi
else
    echo "✅ LinkedIn credentials found in environment"
fi

# Make sure .env is in .gitignore
if [ -f ".env" ] && ! grep -q "^\.env$" .gitignore 2>/dev/null; then
    echo ".env" >> .gitignore
    echo "✅ Added .env to .gitignore"
fi

echo ""
echo "🎯 Quick Start Commands"
echo "======================="
echo ""
echo "1. Test search functionality:"
echo "   ./autopilot -cmd search -keywords 'software engineer' -max 3"
echo ""
echo "2. Run in headless mode:"
echo "   ./autopilot -cmd search -keywords 'data scientist' -max 5 -headless"
echo ""
echo "3. Enable debug logging:"
echo "   ./autopilot -cmd search -keywords 'product manager' -max 2 -debug"
echo ""
echo "4. Send connection requests:"
echo "   ./autopilot -cmd connect -max 2"
echo ""
echo "5. Send messages:"
echo "   ./autopilot -cmd message"
echo ""

# Test the binary
echo "🧪 Testing installation..."
if ./autopilot --help &>/dev/null; then
    echo "✅ Autopilot is working correctly!"
else
    echo "❌ There was an issue with the build. Please check the error messages above."
    exit 1
fi

echo ""
echo "🎉 Setup complete! You're ready to start automating LinkedIn."
echo ""
echo "📖 For detailed usage instructions, see: COMPREHENSIVE_GUIDE.md"
echo "🔗 Full documentation: https://github.com/pankajraikar/autopilot"</content>
<parameter name="filePath">/Users/pankajraikar/Desktop/projects/github/autopilot/quick-start.sh