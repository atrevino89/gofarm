#!/usr/bin/env bash

BASE_URL="http://localhost:8080"

check() {
    description="$1"
    expected="$2"
    actual="$3"

    if [ "$actual" = "$expected" ]; then
        echo "✓ $description ($actual)"
    else
        echo "✗ $description - expected $expected, got $actual"
        exit 1
    fi
}

echo "Running GoFarm smoke tests..."
echo

# --------------------------------------------------
# 1. SETUP: create a user first
# --------------------------------------------------

RESPONSE=$(curl -s \
    -w "\n%{http_code}" \
    -X POST \
    -H "Content-Type: application/json" \
    -d '{
        "name":"Smoke Test",
        "email":"smoke@gofarm.test",
        "password":"123456"
    }' \
    "$BASE_URL/users")

STATUS=$(echo "$RESPONSE" | tail -n1)
BODY=$(echo "$RESPONSE" | sed '$d')

check "POST /users" "201" "$STATUS"

ID=$(printf '%s' "$BODY" |
    python3 -c 'import json,sys; print(json.load(sys.stdin)["id"])')

if [ -z "$ID" ]; then
    echo "✗ POST /users did not return an id"
    exit 1
fi

echo "✓ Test user created: $ID"


# --------------------------------------------------
# 2. GET all users
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    "$BASE_URL/users")

check "GET /users" "200" "$STATUS"


# --------------------------------------------------
# 3. GET created user
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    "$BASE_URL/users/$ID")

check "GET /users/{id}" "200" "$STATUS"


# --------------------------------------------------
# 4. GET nonexistent user
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    "$BASE_URL/users/does-not-exist")

check "GET nonexistent user" "404" "$STATUS"


# --------------------------------------------------
# 5. UPDATE created user
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    -X PUT \
    -H "Content-Type: application/json" \
    -d '{
        "name":"Smoke Test Updated"
    }' \
    "$BASE_URL/users/$ID")

check "PUT /users/{id}" "200" "$STATUS"


# --------------------------------------------------
# 6. Verify update was persisted
# --------------------------------------------------

BODY=$(curl -s "$BASE_URL/users/$ID")

NAME=$(printf '%s' "$BODY" |
    python3 -c 'import json,sys; print(json.load(sys.stdin)["name"])')

if [ "$NAME" = "Smoke Test Updated" ]; then
    echo "✓ PUT persisted the update"
else
    echo "✗ PUT did not persist the update"
    echo "  expected: Smoke Test Updated"
    echo "  actual:   $NAME"
    exit 1
fi


# --------------------------------------------------
# 7. PUT nonexistent user
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    -X PUT \
    -H "Content-Type: application/json" \
    -d '{
        "name":"Nobody"
    }' \
    "$BASE_URL/users/does-not-exist")

check "PUT nonexistent user" "404" "$STATUS"


# --------------------------------------------------
# 8. PUT without ID
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    -X PUT \
    -H "Content-Type: application/json" \
    -d '{
        "name":"Nobody"
    }' \
    "$BASE_URL/users")

check "PUT without id" "400" "$STATUS"


# --------------------------------------------------
# 9. DELETE created user
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    -X DELETE \
    "$BASE_URL/users/$ID")

check "DELETE /users/{id}" "204" "$STATUS"


# --------------------------------------------------
# 10. Verify deleted user no longer exists
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    "$BASE_URL/users/$ID")

check "GET deleted user" "404" "$STATUS"


# --------------------------------------------------
# 11. DELETE nonexistent user
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    -X DELETE \
    "$BASE_URL/users/does-not-exist")

check "DELETE nonexistent user" "404" "$STATUS"


# --------------------------------------------------
# 12. DELETE without ID
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    -X DELETE \
    "$BASE_URL/users")

check "DELETE without id" "400" "$STATUS"


# --------------------------------------------------
# 13. Unsupported method
# --------------------------------------------------

STATUS=$(curl -s \
    -o /dev/null \
    -w "%{http_code}" \
    -X PATCH \
    "$BASE_URL/users")

check "PATCH /users" "405" "$STATUS"


echo
echo "================================="
echo "✓ ALL GOFARM SMOKE TESTS PASSED"
echo "================================="
