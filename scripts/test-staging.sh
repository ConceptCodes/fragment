#!/bin/bash

# Railway Staging Deployment Test Script
# Tests health checks and WebSocket connectivity after deployment

set -e

echo "🧪 Running Railway Staging Deployment Tests..."

# Check if Railway CLI is available
if ! command -v railway &> /dev/null; then
    echo "❌ Railway CLI not found. Please install it first."
    exit 1
fi

# Check authentication
if ! railway status &> /dev/null; then
    echo "❌ Not authenticated with Railway. Please run 'railway login' first."
    exit 1
fi

# Get staging URL
echo "🌐 Getting staging URL..."
STAGING_URL=$(railway domain --environment staging)

if [ -z "$STAGING_URL" ]; then
    echo "❌ Could not get staging URL. Make sure staging environment exists."
    exit 1
fi

echo "✅ Staging URL: $STAGING_URL"

# Test 1: Health Check
echo ""
echo "🏥 Test 1: Health Check (/health)"
HEALTH_RESPONSE=$(curl -s -w "\n%{http_code}" "$STAGING_URL/health")
HEALTH_STATUS=$(echo "$HEALTH_RESPONSE" | tail -n1)

if [ "$HEALTH_STATUS" = "200" ]; then
    echo "✅ Health check passed (HTTP 200)"
else
    echo "❌ Health check failed (HTTP $HEALTH_STATUS)"
    echo "Response: $HEALTH_RESPONSE"
    exit 1
fi

# Test 2: Readiness Check
echo ""
echo "🏥 Test 2: Readiness Check (/health/ready)"
READY_RESPONSE=$(curl -s -w "\n%{http_code}" "$STAGING_URL/health/ready")
READY_STATUS=$(echo "$READY_RESPONSE" | tail -n1)

if [ "$READY_STATUS" = "200" ]; then
    echo "✅ Readiness check passed (HTTP 200)"
else
    echo "❌ Readiness check failed (HTTP $READY_STATUS)"
    echo "Response: $READY_RESPONSE"
    exit 1
fi

# Test 3: WebSocket Upgrade Test
echo ""
echo "🔌 Test 3: WebSocket Connectivity"
echo "Testing WebSocket upgrade to /ws/test-session..."

WS_RESPONSE=$(curl -s -w "\n%{http_code}" -i -N \
     -H "Connection: Upgrade" \
     -H "Upgrade: websocket" \
     -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
     -H "Sec-WebSocket-Version: 13" \
     "$STAGING_URL/ws/test-session")

WS_STATUS=$(echo "$WS_RESPONSE" | grep -i "HTTP/" | head -1 | awk '{print $2}')

if [ "$WS_STATUS" = "101" ]; then
    echo "✅ WebSocket upgrade successful (HTTP 101)"
else
    echo "❌ WebSocket upgrade failed (HTTP $WS_STATUS)"
    echo "Response: $WS_RESPONSE"
fi

# Test 4: Railway Status Check
echo ""
echo "📊 Test 4: Railway Service Status"
railway status --environment staging

echo ""
echo "📋 Railway Services:"
railway services --environment staging

# Test 5: Application Logs
echo ""
echo "📝 Test 5: Recent Application Logs"
echo "Last 20 lines of application logs:"
railway logs --environment staging --tail 20

echo ""
echo "🎉 All tests completed!"
echo ""
echo "📝 Manual Testing Instructions:"
echo "1. Open $STAGING_URL in your browser"
echo "2. Create a new coding session"
echo "3. Test multi-user collaboration (open in multiple tabs)"
echo "4. Test AI autocomplete (requires WebGPU support)"
echo "5. Test file operations and terminal functionality"
echo ""
echo "🐛 If you encounter issues, check:"
echo "- Railway logs: railway logs --environment staging"
echo "- Service status: railway status --environment staging"
echo "- Health endpoints: $STAGING_URL/health and $STAGING_URL/health/ready"