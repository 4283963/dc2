#!/bin/bash
set -e

BASE="http://localhost:8080/api/v1"
RIDER="rider_001"

echo "=== Seeding demo orders ==="

curl -s -X POST "$BASE/orders/seed" \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORD-001",
    "merchant_lng": 116.3912,
    "merchant_lat": 39.9073,
    "merchant_name": "张亮麻辣烫",
    "customer_lng": 116.4100,
    "customer_lat": 39.9150,
    "customer_name": "李明",
    "status": "pending"
  }' | jq .

curl -s -X POST "$BASE/orders/seed" \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORD-002",
    "merchant_lng": 116.4050,
    "merchant_lat": 39.9020,
    "merchant_name": "肯德基国贸店",
    "customer_lng": 116.4200,
    "customer_lat": 39.9100,
    "customer_name": "王芳",
    "status": "pending"
  }' | jq .

curl -s -X POST "$BASE/orders/seed" \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORD-003",
    "merchant_lng": 116.3980,
    "merchant_lat": 39.9120,
    "merchant_name": "星巴克建外店",
    "customer_lng": 116.3880,
    "customer_lat": 39.9180,
    "customer_name": "赵强",
    "status": "pending"
  }' | jq .

echo ""
echo "=== Assigning orders to rider ==="

curl -s -X POST "$BASE/orders/assign" \
  -H "Content-Type: application/json" \
  -d "{\"rider_id\": \"$RIDER\", \"order_ids\": [\"ORD-001\", \"ORD-002\", \"ORD-003\"]}" | jq .

echo ""
echo "=== Simulating GPS report ==="

curl -s -X POST "$BASE/rider/location" \
  -H "Content-Type: application/json" \
  -d "{\"rider_id\": \"$RIDER\", \"lng\": 116.3974, \"lat\": 39.9092}" | jq .

echo ""
echo "=== Done! Connect WebSocket to: ws://localhost:8080/api/v1/rider/ws?rider_id=$RIDER ==="
