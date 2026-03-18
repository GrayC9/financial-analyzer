#!/bin/bash

echo "💰 Finance Analyzer - Quick Start"
echo "=================================="
echo ""

if [ ! -f .env ]; then
    echo "❌ .env file not found!"
    exit 1
fi

if grep -q "ANTHROPIC_API_KEY=$" .env || grep -q "ANTHROPIC_API_KEY=\"\"" .env; then
    echo "⚠️  Warning: ANTHROPIC_API_KEY is not set in .env"
    echo "   AI features will not work without a valid API key"
    echo ""
fi

echo "Checking database..."
createdb finance_app 2>/dev/null && echo "✅ Database created" || echo "ℹ️  Database already exists (this is fine)"

echo ""
echo "🚀 Starting Finance Analyzer..."
echo "   Dashboard: http://localhost:8081"
echo "   Press Ctrl+C to stop"
echo ""

go run cmd/server/main.go
