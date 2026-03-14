#!/bin/bash

# Cleanup script for KubeSage failure scenario test cases

set -e

echo "======================================"
echo "Cleaning up KubeSage Test Scenarios"
echo "======================================"
echo ""

# Check if kubectl is available
if ! command -v kubectl &> /dev/null; then
    echo "Error: kubectl is not installed or not in PATH"
    exit 1
fi

# Ask for confirmation
read -p "This will delete all test deployments from the 'default' namespace. Continue? (y/n) " -n 1 -r
echo ""
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Aborted."
    exit 0
fi

echo ""
echo "Removing test deployments..."
echo ""

# Remove each scenario
for file in \
    "bad-image-deployment.yaml" \
    "missing-cm-deployment.yaml" \
    "oom-deployment.yaml" \
    "failed-scheduling-deployment.yaml" \
    "crashloop-deployment.yaml" \
    "app-configmap.yaml"
do
    if [ -f "$file" ]; then
        echo "Removing: $file"
        kubectl delete -f "$file" --ignore-not-found=true || echo "  Warning: Failed to remove $file"
    fi
done

echo ""
echo "======================================"
echo "Cleanup complete!"
echo "======================================"
