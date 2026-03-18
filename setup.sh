#!/bin/bash

echo "💰 Finance Analyzer - Setup Script"
echo "=================================="
echo ""

if ! command -v psql &> /dev/null; then
    echo "❌ PostgreSQL is not installed. Please install PostgreSQL first."
    echo "   Download from: https://www.postgresql.org/download/"
    exit 1
fi

echo "✅ PostgreSQL found"

if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go first."
    echo "   Download from: https://golang.org/dl/"
    exit 1
fi

echo "✅ Go found ($(go version))"
echo ""

read -sp "Enter PostgreSQL password for user 'postgres': " DB_PASSWORD
echo ""

echo "Creating database..."
PGPASSWORD=$DB_PASSWORD psql -U postgres -c "CREATE DATABASE finance_app;" 2>/dev/null

if [ $? -eq 0 ]; then
    echo "✅ Database 'finance_app' created successfully"
else
    echo "ℹ️  Database 'finance_app' might already exist (this is okay)"
fi

echo ""

echo "Updating .env file..."
sed -i.bak "s/postgres:password@/postgres:$DB_PASSWORD@/" .env
echo "✅ .env file updated"

echo ""
echo "⚠️  IMPORTANT: Add your Anthropic API key to the .env file"
echo "   Get your API key from: https://console.anthropic.com/"
echo ""
echo "   Edit .env and set:"
echo "   ANTHROPIC_API_KEY=your_api_key_here"
echo ""

echo "Installing Go dependencies..."
go mod download
echo "✅ Dependencies installed"

echo ""
echo "🎉 Setup complete!"
echo ""
echo "Next steps:"
echo "1. Edit .env and add your ANTHROPIC_API_KEY"
echo "2. Run: go run cmd/server/main.go"
echo "3. Open http://localhost:8080 in your browser"
echo ""
