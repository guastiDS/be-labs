#!/bin/bash

# Script to install Git hooks for the project
# Run this script after cloning the repository to set up pre-push hooks

echo "🔧 Setting up Git hooks..."

# Get the repository root directory
REPO_ROOT=$(git rev-parse --show-toplevel)

# Check if .githooks directory exists
if [ ! -d "$REPO_ROOT/.githooks" ]; then
    echo "❌ .githooks directory not found in repository root"
    exit 1
fi

# Copy hooks to .git/hooks directory
echo "📁 Copying hooks to .git/hooks..."
cp "$REPO_ROOT/.githooks/"* "$REPO_ROOT/.git/hooks/"

# Make hooks executable
echo "🔐 Making hooks executable..."
chmod +x "$REPO_ROOT/.git/hooks/"*

echo "✅ Git hooks installed successfully!"
echo ""
echo "The following hooks are now active:"
echo "  - pre-commit: Runs 'make lint-fix' before committing"
echo "  - pre-push: Runs 'make lint' and 'make test' before pushing"
echo ""
echo "To disable hooks temporarily, use: git push --no-verify"