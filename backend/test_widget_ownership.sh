#!/bin/bash
set -e

BASE_URL="${BASE_URL:-http://localhost:8080}"
SITE_KEY="${SITE_KEY:-site_demo}"
SITE_KEY_OTHER="${SITE_KEY_OTHER:-site_other}"
ADMIN_TOKEN="${ADMIN_TOKEN:-dev-admin-token}"

echo "=== Widget Ownership & Site Key Validation Tests ==="
echo

# Create widget settings for second site (for cross-site test)
RESP=$(curl -s -w "\n%{http_code}" -X PUT "$BASE_URL/api/admin/widget-settings" \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "site_key": "'"$SITE_KEY_OTHER"'",
    "site_name": "Other Site",
    "allowed_origins": [],
    "appearance": {
      "launcher_type": "pill",
      "panel_layout": "popup",
      "size": 56,
      "position": "bottom-right",
      "background_style": "solid",
      "primary_color": "#FF6B6B"
    }
  }')
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" != "200" ]; then
  echo "  ✗ FAIL: Could not create second site for cross-site tests (HTTP $STATUS)"
  exit 1
fi

# Test 1: Create conversation with valid site_key
echo "Test 1: Create conversation with valid site_key"
RESP=$(curl -s -X POST "$BASE_URL/api/widget/conversations" \
  -H "Content-Type: application/json" \
  -d '{"site_key": "'"$SITE_KEY"'", "visitor_id": "visitor_test_1"}')
CONV_ID=$(echo "$RESP" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
VISITOR_ID=$(echo "$RESP" | grep -o '"visitor_id":"[^"]*"' | cut -d'"' -f4)
if [ -z "$CONV_ID" ]; then
  echo "  ✗ FAIL: No conversation created"
  exit 1
fi
echo "  ✓ PASS: Conversation created: $CONV_ID"
echo

# Test 2: Send message with matching visitor_id and site_key
echo "Test 2: Send message with matching visitor_id and site_key"
RESP=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/widget/messages" \
  -H "Content-Type: application/json" \
  -d '{"conversation_id": "'"$CONV_ID"'", "site_key": "'"$SITE_KEY"'", "visitor_id": "'"$VISITOR_ID"'", "content": "Test message"}')
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" != "200" ]; then
  echo "  ✗ FAIL: Expected 200, got $STATUS"
  echo "$RESP"
  exit 1
fi
echo "  ✓ PASS: Message created"
echo

# Test 3: List messages with matching visitor_id and site_key
echo "Test 3: List messages with matching visitor_id and site_key"
RESP=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/widget/conversations/$CONV_ID/messages?site_key=$SITE_KEY&visitor_id=$VISITOR_ID&limit=10")
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" != "200" ]; then
  echo "  ✗ FAIL: Expected 200, got $STATUS"
  exit 1
fi
echo "  ✓ PASS: Messages retrieved"
echo

# Test 4: Send message with wrong visitor_id (should fail with 403)
echo "Test 4: Send message with wrong visitor_id (should fail)"
RESP=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/widget/messages" \
  -H "Content-Type: application/json" \
  -d '{"conversation_id": "'"$CONV_ID"'", "site_key": "'"$SITE_KEY"'", "visitor_id": "wrong_visitor", "content": "Unauthorized"}')
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" = "200" ]; then
  echo "  ✗ FAIL: Should reject wrong visitor_id"
  exit 1
fi
echo "  ✓ PASS: Rejected wrong visitor_id (HTTP $STATUS)"
echo

# Test 5: List messages with wrong visitor_id (should fail)
echo "Test 5: List messages with wrong visitor_id (should fail)"
RESP=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/widget/conversations/$CONV_ID/messages?site_key=$SITE_KEY&visitor_id=wrong_visitor&limit=10")
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" = "200" ]; then
  echo "  ✗ FAIL: Should reject wrong visitor_id"
  exit 1
fi
echo "  ✓ PASS: Rejected wrong visitor_id (HTTP $STATUS)"
echo

# Test 6: Send message with wrong site_key (should fail)
echo "Test 6: Send message with wrong site_key (cross-site attack)"
RESP=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/widget/messages" \
  -H "Content-Type: application/json" \
  -d '{"conversation_id": "'"$CONV_ID"'", "site_key": "'"$SITE_KEY_OTHER"'", "visitor_id": "'"$VISITOR_ID"'", "content": "Cross-site attack"}')
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" = "200" ]; then
  echo "  ✗ FAIL: Should reject wrong site_key"
  exit 1
fi
echo "  ✓ PASS: Rejected wrong site_key (HTTP $STATUS)"
echo

# Test 7: List messages with wrong site_key (should fail)
echo "Test 7: List messages with wrong site_key (cross-site attack)"
RESP=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/widget/conversations/$CONV_ID/messages?site_key=$SITE_KEY_OTHER&visitor_id=$VISITOR_ID&limit=10")
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" = "200" ]; then
  echo "  ✗ FAIL: Should reject wrong site_key"
  exit 1
fi
echo "  ✓ PASS: Rejected wrong site_key (HTTP $STATUS)"
echo

# Test 8: Send message with missing site_key (should fail)
echo "Test 8: Send message with missing site_key"
RESP=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/widget/messages" \
  -H "Content-Type: application/json" \
  -d '{"conversation_id": "'"$CONV_ID"'", "visitor_id": "'"$VISITOR_ID"'", "content": "No site key"}')
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" = "200" ]; then
  echo "  ✗ FAIL: Should require site_key"
  exit 1
fi
echo "  ✓ PASS: Rejected missing site_key (HTTP $STATUS)"
echo

# Test 9: List messages with missing site_key (should fail)
echo "Test 9: List messages with missing site_key"
RESP=$(curl -s -w "\n%{http_code}" "$BASE_URL/api/widget/conversations/$CONV_ID/messages?visitor_id=$VISITOR_ID&limit=10")
STATUS=$(echo "$RESP" | tail -n1)
if [ "$STATUS" = "200" ]; then
  echo "  ✗ FAIL: Should require site_key"
  exit 1
fi
echo "  ✓ PASS: Rejected missing site_key (HTTP $STATUS)"
echo

echo "=== All 9 tests passed ==="
