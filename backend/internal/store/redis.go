package store

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisStore struct {
	cli *redis.Client
}

func NewRedisStore(addr string, poolSize int) *RedisStore {
	cli := redis.NewClient(&redis.Options{
		Addr:     addr,
		PoolSize: poolSize,
	})
	return &RedisStore{cli: cli}
}

func (s *RedisStore) Client() *redis.Client {
	return s.cli
}

func (s *RedisStore) Ping(ctx context.Context) error {
	return s.cli.Ping(ctx).Err()
}

func (s *RedisStore) UpdateRiderLocation(ctx context.Context, riderID string, lng, lat float64) error {
	key := "riders:geo"
	member := riderID
	return s.cli.GeoAdd(ctx, key, &redis.GeoLocation{
		Longitude: lng,
		Latitude:  lat,
		Name:      member,
	}).Err()
}

func (s *RedisStore) GetRiderLocation(ctx context.Context, riderID string) (float64, float64, error) {
	key := "riders:geo"
	positions, err := s.cli.GeoPos(ctx, key, riderID).Result()
	if err != nil {
		return 0, 0, err
	}
	if len(positions) == 0 || positions[0] == nil {
		return 0, 0, fmt.Errorf("rider %s not found in geo index", riderID)
	}
	return positions[0].Longitude, positions[0].Latitude, nil
}

func (s *RedisStore) DistanceTo(ctx context.Context, riderID string, lng, lat float64) (float64, error) {
	key := "riders:geo"
	destMember := fmt.Sprintf("tmp:%s:%f:%f", riderID, lng, lat)

	pipe := s.cli.Pipeline()
	pipe.GeoAdd(ctx, key, &redis.GeoLocation{Longitude: lng, Latitude: lat, Name: destMember})
	distCmd := pipe.GeoDist(ctx, key, riderID, destMember, "m")
	pipe.ZRem(ctx, key, destMember)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}
	return distCmd.Val(), nil
}

func (s *RedisStore) SetRiderOrders(ctx context.Context, riderID string, orderIDs []string) error {
	key := fmt.Sprintf("rider:%s:orders", riderID)
	pipe := s.cli.Pipeline()
	pipe.Del(ctx, key)
	for _, oid := range orderIDs {
		pipe.RPush(ctx, key, oid)
	}
	pipe.Expire(ctx, key, 8*time.Hour)
	_, err := pipe.Exec(ctx)
	return err
}

func (s *RedisStore) GetRiderOrders(ctx context.Context, riderID string) ([]string, error) {
	key := fmt.Sprintf("rider:%s:orders", riderID)
	vals, err := s.cli.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, err
	}
	return vals, nil
}

func (s *RedisStore) SetOrderInfo(ctx context.Context, orderID string, mLng, mLat float64, mName string, cLng, cLat float64, cName string) error {
	key := fmt.Sprintf("order:%s", orderID)
	return s.cli.HSet(ctx, key,
		"merchant_lng", strconv.FormatFloat(mLng, 'f', -1, 64),
		"merchant_lat", strconv.FormatFloat(mLat, 'f', -1, 64),
		"merchant_name", mName,
		"customer_lng", strconv.FormatFloat(cLng, 'f', -1, 64),
		"customer_lat", strconv.FormatFloat(cLat, 'f', -1, 64),
		"customer_name", cName,
	).Err()
}

func (s *RedisStore) GetOrderInfo(ctx context.Context, orderID string) (map[string]string, error) {
	key := fmt.Sprintf("order:%s", orderID)
	return s.cli.HGetAll(ctx, key).Result()
}
