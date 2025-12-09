package consistency

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// DistributedLock 分布式锁接口
type DistributedLock interface {
	Lock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	Unlock(ctx context.Context, key string) error
	TryLock(ctx context.Context, key string, ttl time.Duration) (bool, error)
}

// RedisLock Redis分布式锁实现
type RedisLock struct {
	client *redis.Client
}

// NewRedisLock 创建Redis分布式锁
func NewRedisLock(client *redis.Client) *RedisLock {
	return &RedisLock{client: client}
}

// Lock 获取锁（阻塞式）
func (rl *RedisLock) Lock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	lockKey := fmt.Sprintf("lock:%s", key)
	
	for {
		select {
		case <-ctx.Done():
			return false, ctx.Err()
		default:
			// 尝试获取锁
			result, err := rl.client.SetNX(ctx, lockKey, "locked", ttl).Result()
			if err != nil {
				return false, err
			}
			
			if result {
				return true, nil
			}
			
			// 短暂等待后重试
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// TryLock 尝试获取锁（非阻塞）
func (rl *RedisLock) TryLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	lockKey := fmt.Sprintf("lock:%s", key)
	result, err := rl.client.SetNX(ctx, lockKey, "locked", ttl).Result()
	if err != nil {
		return false, err
	}
	return result, nil
}

// Unlock 释放锁
func (rl *RedisLock) Unlock(ctx context.Context, key string) error {
	lockKey := fmt.Sprintf("lock:%s", key)
	return rl.client.Del(ctx, lockKey).Err()
}

// TwoPhaseCommit 两阶段提交接口
type TwoPhaseCommit interface {
	Prepare(ctx context.Context, transactionID string, participants []string) error
	Commit(ctx context.Context, transactionID string) error
	Rollback(ctx context.Context, transactionID string) error
}

// RedisTwoPhaseCommit Redis实现的2PC
type RedisTwoPhaseCommit struct {
	client *redis.Client
}

// NewRedisTwoPhaseCommit 创建2PC实例
func NewRedisTwoPhaseCommit(client *redis.Client) *RedisTwoPhaseCommit {
	return &RedisTwoPhaseCommit{client: client}
}

// Prepare 准备阶段
func (tpc *RedisTwoPhaseCommit) Prepare(ctx context.Context, transactionID string, participants []string) error {
	txKey := fmt.Sprintf("tx:%s", transactionID)
	
	// 记录参与者状态为prepare
	for _, participant := range participants {
		participantKey := fmt.Sprintf("%s:%s", txKey, participant)
		if err := tpc.client.Set(ctx, participantKey, "prepare", 10*time.Minute).Err(); err != nil {
			return err
		}
	}
	
	return nil
}

// Commit 提交阶段
func (tpc *RedisTwoPhaseCommit) Commit(ctx context.Context, transactionID string) error {
	txKey := fmt.Sprintf("tx:%s", transactionID)
	
	// 获取所有参与者
	keys, err := tpc.client.Keys(ctx, txKey+":*").Result()
	if err != nil {
		return err
	}
	
	// 检查所有参与者是否都准备好
	for _, key := range keys {
		status := tpc.client.Get(ctx, key).Val()
		if status != "prepare" && status != "commit" {
			return fmt.Errorf("participant %s not ready for commit", key)
		}
	}
	
	// 设置所有参与者为commit状态
	pipeline := tpc.client.Pipeline()
	for _, key := range keys {
		pipeline.Set(ctx, key, "commit", 10*time.Minute)
	}
	_, err = pipeline.Exec(ctx)
	
	return err
}

// Rollback 回滚阶段
func (tpc *RedisTwoPhaseCommit) Rollback(ctx context.Context, transactionID string) error {
	txKey := fmt.Sprintf("tx:%s", transactionID)
	
	// 获取所有参与者
	keys, err := tpc.client.Keys(ctx, txKey+":*").Result()
	if err != nil {
		return err
	}
	
	// 删除所有参与者状态
	pipeline := tpc.client.Pipeline()
	for _, key := range keys {
		pipeline.Del(ctx, key)
	}
	_, err = pipeline.Exec(ctx)
	
	return err
}