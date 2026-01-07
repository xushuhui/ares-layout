package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

func MSetString[T any](ctx context.Context, rc *redis.Client, keyFunc func(T) string, objs []T, expiration time.Duration) error {
	pipe := rc.Pipeline()

	for _, obj := range objs {
		key := keyFunc(obj)
		val, err := json.Marshal(obj)
		if err != nil {
			return fmt.Errorf("jsonMarshal %s error: %w", key, err)
		}
		pipe.Set(ctx, key, val, expiration)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("pipelineExec error: %w", err)
	}

	return nil
}

func SetString[T any](ctx context.Context, rc *redis.Client, key string, obj T, expiration time.Duration) error {
	val, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("jsonMarshal error: %w", err)
	}
	err = rc.Set(ctx, key, val, expiration).Err()
	if err != nil {
		return fmt.Errorf("setString error: %w", err)
	}

	return nil
}

func GetString[T any](ctx context.Context, rc *redis.Client, key string) (T, error) {
	var result T
	val, err := rc.Get(ctx, key).Bytes()
	if err != nil {
		return result, fmt.Errorf("getString error: %w", err)
	}

	err = json.Unmarshal(val, &result)
	if err != nil {
		return result, fmt.Errorf("jsonUnmarshal error: %w", err)
	}

	return result, nil
}

func MGetString[T any](ctx context.Context, rc *redis.Client, keys []string) ([]T, []string, error) {
	results := make([]T, 0, len(keys))
	missingKeys := make([]string, 0, len(keys))

	pipe := rc.Pipeline()
	cmds := make([]*redis.StringCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.Get(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, keys, fmt.Errorf("pipelineExec error: %w", err)
	}

	for i, cmd := range cmds {
		b, err := cmd.Bytes()
		if errors.Is(err, redis.Nil) {
			missingKeys = append(missingKeys, keys[i])
			continue
		}
		if err != nil {
			return nil, keys, fmt.Errorf("getString error: %w", err)
		}

		var obj T
		err = json.Unmarshal(b, &obj)
		if err != nil {
			return nil, keys, fmt.Errorf("jsonUnmarshal error: %w", err)
		}
		results = append(results, obj)
	}

	return results, missingKeys, nil
}

func GetArrayString[T any](ctx context.Context, rc *redis.Client, key string) ([]T, error) {
	b, err := rc.Get(ctx, key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("getString error: %w", err)
	}
	results := make([]T, 0)
	err = json.Unmarshal(b, &results)
	if err != nil {
		return nil, fmt.Errorf("jsonUnmarshal error: %w", err)
	}
	return results, nil
}

// ArrayStringResult represents the result of a batch get array operation for a single key
type ArrayStringResult[T any] struct {
	Key   string
	Value []T
	Found bool
	Error error
}

// MGetArrayString batch gets multiple arrays, returns results in the same order as keys
// Use ArrayStringResult to check if each key was found and handle errors individually
func MGetArrayString[T any](ctx context.Context, rc *redis.Client, keys []string) []ArrayStringResult[T] {
	results := make([]ArrayStringResult[T], len(keys))
	if len(keys) == 0 {
		return results
	}

	pipe := rc.Pipeline()
	cmds := make([]*redis.StringCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.Get(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		// If pipeline fails entirely, mark all as errors
		for i, key := range keys {
			results[i] = ArrayStringResult[T]{Key: key, Found: false, Error: err}
		}
		return results
	}

	for i, cmd := range cmds {
		results[i].Key = keys[i]

		b, err := cmd.Bytes()
		if errors.Is(err, redis.Nil) {
			results[i].Found = false
			continue
		}
		if err != nil {
			results[i].Error = fmt.Errorf("getString error: %w", err)
			continue
		}

		var arr []T
		err = json.Unmarshal(b, &arr)
		if err != nil {
			results[i].Error = fmt.Errorf("jsonUnmarshal error: %w", err)
			continue
		}

		results[i].Value = arr
		results[i].Found = true
	}

	return results
}

// MGetArrayStringMap batch gets multiple arrays and returns as a map
// Only returns successfully retrieved arrays, missing or error keys are omitted
func MGetArrayStringMap[T any](ctx context.Context, rc *redis.Client, keys []string) (map[string][]T, error) {
	resultMap := make(map[string][]T, len(keys))

	arrayResults := MGetArrayString[T](ctx, rc, keys)

	for _, result := range arrayResults {
		if result.Error != nil {
			return nil, result.Error
		}
		if result.Found {
			resultMap[result.Key] = result.Value
		}
	}

	return resultMap, nil
}

// MGetArrayStringSimple batch gets multiple arrays, returns only found arrays and missing keys
// This is a simpler version for backward compatibility with MGetString style
func MGetArrayStringSimple[T any](ctx context.Context, rc *redis.Client, keys []string) (map[string][]T, []string, error) {
	resultMap := make(map[string][]T, len(keys))
	missingKeys := make([]string, 0)

	arrayResults := MGetArrayString[T](ctx, rc, keys)

	for _, result := range arrayResults {
		if result.Error != nil {
			return nil, keys, result.Error
		}
		if result.Found {
			resultMap[result.Key] = result.Value
		} else {
			missingKeys = append(missingKeys, result.Key)
		}
	}

	return resultMap, missingKeys, nil
}

// ZSetResult represents the result of a batch sorted set operation for a single key
type ZSetResult struct {
	Key    string
	Values []redis.Z // redis.Z contains Member (string) and Score (float64)
	Found  bool
	Error  error
}

// MGetZSetRange batch gets multiple sorted sets with range [start, stop]
// start and stop are 0-based indexes, -1 means the last element
// Returns results in ascending order (lowest to highest score)
// Returns results in the same order as keys
func MGetZSetRange(ctx context.Context, rc *redis.Client, keys []string, start, stop int64) []ZSetResult {
	results := make([]ZSetResult, len(keys))
	if len(keys) == 0 {
		return results
	}

	pipe := rc.Pipeline()
	cmds := make([]*redis.ZSliceCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.ZRangeWithScores(ctx, key, start, stop)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		// If pipeline fails entirely, mark all as errors
		for i, key := range keys {
			results[i] = ZSetResult{Key: key, Found: false, Error: err}
		}
		return results
	}

	for i, cmd := range cmds {
		results[i].Key = keys[i]

		values, err := cmd.Result()
		if errors.Is(err, redis.Nil) || len(values) == 0 {
			results[i].Found = false
			continue
		}
		if err != nil {
			results[i].Error = fmt.Errorf("zrange error: %w", err)
			continue
		}

		results[i].Values = values
		results[i].Found = true
	}

	return results
}

// MGetZSetRevRange batch gets multiple sorted sets with range [start, stop] in reverse order
// start and stop are 0-based indexes, -1 means the last element
// Returns results in descending order (highest to lowest score)
// Returns results in the same order as keys
func MGetZSetRevRange(ctx context.Context, rc *redis.Client, keys []string, start, stop int64) []ZSetResult {
	results := make([]ZSetResult, len(keys))
	if len(keys) == 0 {
		return results
	}

	pipe := rc.Pipeline()
	cmds := make([]*redis.ZSliceCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.ZRevRangeWithScores(ctx, key, start, stop)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		// If pipeline fails entirely, mark all as errors
		for i, key := range keys {
			results[i] = ZSetResult{Key: key, Found: false, Error: err}
		}
		return results
	}

	for i, cmd := range cmds {
		results[i].Key = keys[i]

		values, err := cmd.Result()
		if errors.Is(err, redis.Nil) || len(values) == 0 {
			results[i].Found = false
			continue
		}
		if err != nil {
			results[i].Error = fmt.Errorf("zrevrange error: %w", err)
			continue
		}

		results[i].Values = values
		results[i].Found = true
	}

	return results
}

// MGetZSetAll batch gets all members from multiple sorted sets in ascending order
// This is a convenience wrapper for MGetZSetRange(ctx, rc, keys, 0, -1)
func MGetZSetAll(ctx context.Context, rc *redis.Client, keys []string) []ZSetResult {
	return MGetZSetRange(ctx, rc, keys, 0, -1)
}

// MGetZSetRevAll batch gets all members from multiple sorted sets in descending order
// This is a convenience wrapper for MGetZSetRevRange(ctx, rc, keys, 0, -1)
func MGetZSetRevAll(ctx context.Context, rc *redis.Client, keys []string) []ZSetResult {
	return MGetZSetRevRange(ctx, rc, keys, 0, -1)
}

// MGetZSetRangeMap batch gets multiple sorted sets and returns as a map in ascending order
func MGetZSetRangeMap(ctx context.Context, rc *redis.Client, keys []string, start, stop int64) (map[string][]redis.Z, error) {
	resultMap := make(map[string][]redis.Z, len(keys))

	zsetResults := MGetZSetRange(ctx, rc, keys, start, stop)

	for _, result := range zsetResults {
		if result.Error != nil {
			return nil, result.Error
		}
		if result.Found {
			resultMap[result.Key] = result.Values
		}
	}

	return resultMap, nil
}

// MGetZSetRevRangeMap batch gets multiple sorted sets and returns as a map in descending order
func MGetZSetRevRangeMap(ctx context.Context, rc *redis.Client, keys []string, start, stop int64) (map[string][]redis.Z, error) {
	resultMap := make(map[string][]redis.Z, len(keys))

	zsetResults := MGetZSetRevRange(ctx, rc, keys, start, stop)

	for _, result := range zsetResults {
		if result.Error != nil {
			return nil, result.Error
		}
		if result.Found {
			resultMap[result.Key] = result.Values
		}
	}

	return resultMap, nil
}

// ZSetCardResult represents the result of a batch ZCARD operation
type ZSetCardResult struct {
	Key   string
	Count int64
	Error error
}

// MGetZSetCard batch gets the cardinality (number of members) of multiple sorted sets
func MGetZSetCard(ctx context.Context, rc *redis.Client, keys []string) []ZSetCardResult {
	results := make([]ZSetCardResult, len(keys))
	if len(keys) == 0 {
		return results
	}

	pipe := rc.Pipeline()
	cmds := make([]*redis.IntCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.ZCard(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		// If pipeline fails entirely, mark all as errors
		for i, key := range keys {
			results[i] = ZSetCardResult{Key: key, Count: 0, Error: err}
		}
		return results
	}

	for i, cmd := range cmds {
		results[i].Key = keys[i]

		count, err := cmd.Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			results[i].Error = fmt.Errorf("zcard error: %w", err)
			continue
		}

		results[i].Count = count
	}

	return results
}

// MGetZSetCardMap batch gets cardinality and returns as a map
func MGetZSetCardMap(ctx context.Context, rc *redis.Client, keys []string) (map[string]int64, error) {
	resultMap := make(map[string]int64, len(keys))

	cardResults := MGetZSetCard(ctx, rc, keys)

	for _, result := range cardResults {
		if result.Error != nil {
			return nil, result.Error
		}
		resultMap[result.Key] = result.Count
	}

	return resultMap, nil
}

// ZSetRangeByScoreResult represents the result of a batch ZRANGEBYSCORE operation
type ZSetRangeByScoreResult struct {
	Key    string
	Values []redis.Z
	Found  bool
	Error  error
}

// MGetZSetRangeByScore batch gets members from multiple sorted sets by score range
// min and max can be "-inf", "+inf", or numeric values
// Use "(" prefix for exclusive range, e.g., "(5" means > 5
func MGetZSetRangeByScore(ctx context.Context, rc *redis.Client, keys []string, min, max string) []ZSetRangeByScoreResult {
	results := make([]ZSetRangeByScoreResult, len(keys))
	if len(keys) == 0 {
		return results
	}

	pipe := rc.Pipeline()
	cmds := make([]*redis.ZSliceCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.ZRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
			Min: min,
			Max: max,
		})
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		// If pipeline fails entirely, mark all as errors
		for i, key := range keys {
			results[i] = ZSetRangeByScoreResult{Key: key, Found: false, Error: err}
		}
		return results
	}

	for i, cmd := range cmds {
		results[i].Key = keys[i]

		values, err := cmd.Result()
		if errors.Is(err, redis.Nil) || len(values) == 0 {
			results[i].Found = false
			continue
		}
		if err != nil {
			results[i].Error = fmt.Errorf("zrangebyscore error: %w", err)
			continue
		}

		results[i].Values = values
		results[i].Found = true
	}

	return results
}
