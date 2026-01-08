#!/bin/bash
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR/.."

workerName=$1
if [ -z "$workerName" ]; then
    echo "Usage: $0 <worker-name>"
    exit 1
fi

if [ -f "./bin/$workerName.zip" ]; then
    rm -rf "./bin/$workerName.zip"
fi

echo "Building $workerName..."
CGO_ENABLED=1 go build -o ./bin/bootstrap ./cmd/workers/$workerName
if [ $? -ne 0 ]; then
    echo "Build failed"
    exit 1
fi

echo "Building $workerName done"
echo "Zipping $workerName..."

zip -j "./bin/$workerName.zip" "./bin/bootstrap"

# remove binary after zipping
rm "./bin/bootstrap"
