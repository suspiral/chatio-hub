#!/bin/bash
# Integration test for trace sanitization
#
# This script tests that:
# 1. Widget REST response does not include full reasoning_trace
# 2. Public trace does not contain sensitive data
# 3. Admin REST receives the full trace

set -e

API_BASE="${API_BASE:-http://localhost:8080/api}"
SITE_KEY="${SITE_KEY:-site_demo}"
ADMIN_TOKEN="${ADMIN_TOKEN:-dev-admin-token}"

echo "=== Trace Sanitization Integration Tests ==="
echo "API Base: $API_BASE"
echo ""

# Helper functions
contains_sensitive() {
    local response="$1"

    # Check for sensitive fields that should NOT appear in widget responses
    if echo "$response" | grep -q '"type":"memory"'; then
        echo "❌ Contains memory trace (sensitive)"
        return 0
    fi

    if echo "$response" | grep -q '"type":"intent"'; then
        echo "❌ Contains intent trace (sensitive)"
        return 0
    fi

    if echo "$response" | grep -q '"type":"reasoning"'; then
        echo "❌ Contains reasoning trace (sensitive)"
        return 0
    fi

    if echo "$response" | grep -q '"token_usage"'; then
        echo "❌ Contains token_usage (sensitive)"
        return 0
    fi

    if echo "$response" | grep -q '"api_key"\|"internal_params"'; then
        echo "❌ Contains internal step data (sensitive)"
        return 0
    fi

    return 1
}

contains_public_trace() {
    local response="$1"

    if echo "$response" | grep -q '"processing_trace"'; then
        return 0
    fi

    return 1
}

# Test 1: Create conversation and send message
echo "[Test 1] Create conversation and trigger AI response..."
VISITOR_ID="visitor_test_$(date +%s)"
CONV_RESPONSE=$(curl -s -X POST "$API_BASE/widget/conversations" \
    -H "Content-Type: application/json" \
    -d "{\"site_key\":\"$SITE_KEY\",\"visitor_id\":\"$VISITOR_ID\",\"metadata\":{}}")

CONV_ID=$(echo "$CONV_RESPONSE" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)

if [ -z "$CONV_ID" ]; then
    echo "❌ Failed to create conversation"
    exit 1
fi

echo "✓ Conversation created: $CONV_ID"

# Send a message to trigger AI response
curl -s -X POST "$API_BASE/widget/messages" \
    -H "Content-Type: application/json" \
    -d "{\"site_key\":\"$SITE_KEY\",\"conversation_id\":\"$CONV_ID\",\"visitor_id\":\"$VISITOR_ID\",\"content\":\"你们的产品支持什么功能？\"}" > /dev/null

echo "✓ Message sent, waiting for AI response..."

WIDGET_RESPONSE=""
for _ in $(seq 1 45); do
    WIDGET_RESPONSE=$(curl -s "$API_BASE/widget/conversations/$CONV_ID/messages?site_key=$SITE_KEY&visitor_id=$VISITOR_ID&limit=50")
    if echo "$WIDGET_RESPONSE" | grep -q '"sender_type":"assistant"' && contains_public_trace "$WIDGET_RESPONSE"; then
        break
    fi
    sleep 1
done

if ! echo "$WIDGET_RESPONSE" | grep -q '"sender_type":"assistant"'; then
    echo "❌ Timed out waiting for an assistant response"
    exit 1
fi

if ! contains_public_trace "$WIDGET_RESPONSE"; then
    echo "❌ Assistant response did not contain processing_trace"
    exit 1
fi

# Test 2: Widget REST response should NOT contain full reasoning_trace
echo "[Test 2] Check Widget REST response for sensitive data..."
if contains_sensitive "$WIDGET_RESPONSE"; then
    echo "Response preview:"
    echo "$WIDGET_RESPONSE" | head -50
    exit 1
fi

echo "✓ Widget REST response does not contain sensitive trace data"

echo "✓ Widget REST response contains processing_trace"

# Test 4: Admin REST response should contain full reasoning_trace
echo "[Test 4] Check Admin REST response contains full trace..."
ADMIN_RESPONSE=$(curl -s "$API_BASE/admin/conversations/$CONV_ID/messages" \
    -H "Authorization: Bearer $ADMIN_TOKEN")

if ! echo "$ADMIN_RESPONSE" | grep -q '"reasoning_trace"'; then
    echo "❌ Admin response does not contain reasoning_trace"
    exit 1
else
    echo "✓ Admin REST response contains full reasoning_trace"

    # Admin should have detailed trace types
    if echo "$ADMIN_RESPONSE" | grep -q '"type":"memory"' || \
       echo "$ADMIN_RESPONSE" | grep -q '"type":"intent"' || \
       echo "$ADMIN_RESPONSE" | grep -q '"type":"reasoning"'; then
        echo "✓ Admin trace contains detailed step types"
    fi
fi

# Test 5: Verify public trace structure
echo "[Test 5] Verify public trace structure..."
PUBLIC_STEPS=$(echo "$WIDGET_RESPONSE" | grep -o '"processing_trace":{[^}]*"steps":\[' | wc -l)

if [ "$PUBLIC_STEPS" -gt 0 ]; then
    echo "✓ Public trace has steps array"

    # Check for public step types
    if echo "$WIDGET_RESPONSE" | grep -q '"type":"understanding"' || \
       echo "$WIDGET_RESPONSE" | grep -q '"type":"search"' || \
       echo "$WIDGET_RESPONSE" | grep -q '"type":"generating"'; then
        echo "✓ Public trace uses sanitized step types (understanding/search/generating)"
    fi

    # Check for summary field
    if echo "$WIDGET_RESPONSE" | grep -q '"summary":"'; then
        echo "✓ Public trace includes summary field"
    fi
fi

echo ""
echo "=== All Sanitization Tests Passed ✓ ==="
