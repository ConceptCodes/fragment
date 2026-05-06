#!/bin/bash

# Railway Staging Deployment Script
# This script deploys the Fragment WebSocket system to Railway staging environment

set -e

echo "🚀 Starting Railway Staging Deployment..."

# Check if Railway CLI is installed
if ! command -v railway &> /dev/null; then
    echo "❌ Railway CLI not found. Installing..."
    npm install -g @railway/cli
fi

# Check if user is authenticated
if ! railway status &> /dev/null; then
    echo "❌ Not authenticated with Railway. Please run 'railway login' first."
    exit 1
fi

echo "✅ Railway CLI ready"

# Initialize Railway project (if not already done)
if ! railway status | grep -q "Project:"; then
    echo "📦 Initializing Railway project..."
    railway init
fi

# Link to existing project or create new one
echo "🔗 Linking to Railway project..."
railway link

# Check current project status
echo "📊 Current Railway project status:"
railway status

echo ""
echo "📋 Railway services:"
railway services

# Deploy to staging environment
echo "🚀 Deploying to staging environment..."
railway up --environment staging

# Wait for deployment to complete
echo "⏳ Waiting for deployment to complete..."
sleep 30

# Check deployment status
echo "📊 Deployment status:"
railway status

# Get the staging URL
echo "🌐 Getting staging URL..."
STAGING_URL=$(railway domain --environment staging)
echo "Staging URL: $STAGING_URL"

# Test health checks
echo "🏥 Testing health checks..."
echo "Testing /health endpoint..."
curl -i "$STAGING_URL/health" || echo "❌ Health check failed"

echo ""
echo "Testing /health/ready endpoint..."
curl -i "$STAGING_URL/health/ready" || echo "❌ Ready check failed"

# Test WebSocket connectivity
echo "🔌 Testing WebSocket connectivity..."
curl -i -N -H "Connection: Upgrade" \
     -H "Upgrade: websocket" \
     -H "Sec-WebSocket-Key: test" \
     -H "Sec-WebSocket-Version: 13" \
     "$STAGING_URL/ws/test-session" || echo "❌ WebSocket test failed"

echo ""
echo "🎉 Railway staging deployment completed!"
echo "Staging URL: $STAGING_URL"
echo ""
echo "📝 Next steps:"
echo "1. Test the application manually in your browser"
echo "2. Verify WebSocket connectivity with real clients"
echo "3. Run the QA test scenarios"
echo "4. Create git tag for this deployment"