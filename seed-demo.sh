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
echo "=== [顺路单测试] 推一个同店散单给骑手（商家在 ORD-001 张亮麻辣烫隔壁） ==="

curl -s -X POST "$BASE/opportunities/check" \
  -H "Content-Type: application/json" \
  -d '{
    "rider_id": "rider_001",
    "candidate": {
      "order_id": "ORD-SAME-STORE",
      "merchant_lng": 116.3913,
      "merchant_lat": 39.90735,
      "merchant_name": "张亮麻辣烫(同店)",
      "customer_lng": 116.4080,
      "customer_lat": 39.9140,
      "customer_name": "同小区王女士"
    },
    "skip_seed": false
  }' | jq .

echo ""
echo "=== [顺路单测试] 推一个远在天边的单子给骑手（应该返回 not_opportunity） ==="

curl -s -X POST "$BASE/opportunities/check" \
  -H "Content-Type: application/json" \
  -d '{
    "rider_id": "rider_001",
    "candidate": {
      "order_id": "ORD-FAR-AWAY",
      "merchant_lng": 121.4737,
      "merchant_lat": 31.2304,
      "merchant_name": "上海的一家店",
      "customer_lng": 121.4800,
      "customer_lat": 31.2400,
      "customer_name": "上海顾客"
    },
    "skip_seed": false
  }' | jq .

echo ""
echo "=== [顺路单测试] 接受上面的同店顺路单（如果有的话，抄 opportunity_id） ==="
echo "  curl -X POST $BASE/rider/opportunities/accept -H 'Content-Type: application/json' -d '{\"rider_id\":\"rider_001\",\"opportunity_id\":\"<抄上面返回的 opportunity_id>\"}'"

echo ""
echo "=== Done! Connect WebSocket to: ws://localhost:8080/api/v1/rider/ws?rider_id=$RIDER ==="
echo "    会同时收到 route_update 和 opportunity_push 两种消息（通过 type 字段区分）"
