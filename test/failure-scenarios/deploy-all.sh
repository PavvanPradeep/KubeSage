#!/bin/bash

set -e

echo "======================================"
echo "KubeSage Failure Scenario Deployment"
echo "======================================"
echo ""

# Check if kubectl is available
if ! command -v kubectl &> /dev/null; then
    echo "Error: kubectl is not installed or not in PATH"
    exit 1
fi


CONTEXT=$(kubectl config current-context 2>/dev/null || echo "unknown")
echo "Using kubectl context: $CONTEXT"
echo ""


read -p "This will deploy 5 failure scenarios to the 'default' namespace. Continue? (y/n) " -n 1 -r
echo ""
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Aborted."
    exit 0
fi

echo ""
echo "Deploying test scenarios..."
echo ""

for file in \
    "bad-image-deployment.yaml" \
    "missing-cm-deployment.yaml" \
    "oom-deployment.yaml" \
    "failed-scheduling-deployment.yaml" \
    "crashloop-deployment.yaml"
do
    echo "Deploying: $file"
    kubectl apply -f "$file" || echo "  Warning: Failed to deploy $file"
done

echo ""
echo "======================================"
echo "Waiting for pods to enter failure states"
echo "======================================"
echo ""

sleep 10
kubectl get pods -n default --no-headers

echo ""
echo "======================================"
echo "Deployment complete!"
echo ""
echo "Next steps:"
echo "1. In another terminal, run:"
echo "   ./kubesage watch --namespace default --auto-remediate"
echo ""
echo "2. Watch the pods enter failure states:"
echo "   kubectl get pods -w -n default"
echo ""
echo "3. Monitor KubeSage output for debugging and remediation"
echo ""
echo "To clean up, run:"
echo "   ./cleanup-all.sh"
echo "======================================"
