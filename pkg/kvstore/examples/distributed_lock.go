package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
	// 导入实现包
	_ "github.com/caryxiao/ddt-go/pkg/kvstore/memory"
)

// DistributedLock 分布式锁实现
type DistributedLock struct {
	store kvstore.Store
	key   string
	token string
	ttl   time.Duration
}

// NewDistributedLock 创建分布式锁
func NewDistributedLock(store kvstore.Store, key string, ttl time.Duration) *DistributedLock {
	return &DistributedLock{
		store: store,
		key:   key,
		token: fmt.Sprintf("lock_%d_%d", time.Now().UnixNano(), getRandID()),
		ttl:   ttl,
	}
}

// Lock 获取锁
func (dl *DistributedLock) Lock(ctx context.Context) (bool, error) {
	// 使用比较并交换原子操作获取锁
	acquired, err := dl.store.CompareAndSwap(ctx, dl.key, "", dl.token, dl.ttl)
	if err != nil {
		return false, fmt.Errorf("failed to acquire lock: %w", err)
	}

	if acquired {
		fmt.Printf("🔒 Lock acquired: %s (token: %s)\n", dl.key, dl.token)
	} else {
		fmt.Printf("🚫 Lock busy: %s\n", dl.key)
	}

	return acquired, nil
}

// Unlock 释放锁
func (dl *DistributedLock) Unlock(ctx context.Context) error {
	// 只有持有正确token的进程才能释放锁
	released, err := dl.store.CompareAndSwap(ctx, dl.key, dl.token, "")
	if err != nil {
		return fmt.Errorf("failed to release lock: %w", err)
	}

	if released {
		fmt.Printf("🔓 Lock released: %s (token: %s)\n", dl.key, dl.token)
	} else {
		fmt.Printf("⚠️  Lock not held or expired: %s (token: %s)\n", dl.key, dl.token)
	}

	return nil
}

// TryLockWithRetry 带重试的锁获取
func (dl *DistributedLock) TryLockWithRetry(ctx context.Context, maxRetries int, retryInterval time.Duration) (bool, error) {
	for i := 0; i <= maxRetries; i++ {
		acquired, err := dl.Lock(ctx)
		if err != nil {
			return false, err
		}

		if acquired {
			return true, nil
		}

		if i < maxRetries {
			fmt.Printf("⏳ Lock busy, retrying in %v... (attempt %d/%d)\n", retryInterval, i+1, maxRetries)
			select {
			case <-ctx.Done():
				return false, ctx.Err()
			case <-time.After(retryInterval):
				// 继续重试
			}
		}
	}

	return false, nil
}

// getRandID 生成随机ID（简化版）
func getRandID() int64 {
	return time.Now().UnixNano() % 1000000
}

// 模拟业务操作
func performCriticalOperation(workerID int, duration time.Duration) {
	fmt.Printf("🔧 Worker %d: Performing critical operation for %v\n", workerID, duration)
	time.Sleep(duration)
	fmt.Printf("✅ Worker %d: Operation completed\n", workerID)
}

func main() {
	// 创建存储
	config := kvstore.GetDefaultConfig(kvstore.StoreTypeMemory)
	store, err := kvstore.NewStore(config)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	fmt.Println("=== 分布式锁演示 ===\n")

	// 示例1：基础锁使用
	basicLockExample(store)

	// 示例2：多协程竞争锁
	concurrentLockExample(store)

	// 示例3：锁超时自动释放
	lockTimeoutExample(store)

	// 示例4：带重试的锁获取
	retryLockExample(store)
}

func basicLockExample(store kvstore.Store) {
	fmt.Println("1. 基础锁使用示例")
	fmt.Println("----------------")

	ctx := context.Background()
	lockKey := "resource:basic"

	// 创建锁
	lock := NewDistributedLock(store, lockKey, 5*time.Second)

	// 获取锁
	acquired, err := lock.Lock(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if acquired {
		// 执行临界区操作
		performCriticalOperation(1, 2*time.Second)

		// 释放锁
		err = lock.Unlock(ctx)
		if err != nil {
			log.Printf("Failed to unlock: %v", err)
		}
	}

	fmt.Println()
}

func concurrentLockExample(store kvstore.Store) {
	fmt.Println("2. 多协程竞争锁示例")
	fmt.Println("------------------")

	ctx := context.Background()
	lockKey := "resource:shared"
	numWorkers := 3

	var wg sync.WaitGroup

	// 启动多个工作协程
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			lock := NewDistributedLock(store, lockKey, 3*time.Second)

			// 尝试获取锁
			acquired, err := lock.TryLockWithRetry(ctx, 5, 500*time.Millisecond)
			if err != nil {
				log.Printf("Worker %d: Error acquiring lock: %v", workerID, err)
				return
			}

			if acquired {
				// 执行临界区操作
				performCriticalOperation(workerID, 1*time.Second)

				// 释放锁
				err = lock.Unlock(ctx)
				if err != nil {
					log.Printf("Worker %d: Failed to unlock: %v", workerID, err)
				}
			} else {
				fmt.Printf("❌ Worker %d: Failed to acquire lock after retries\n", workerID)
			}
		}(i)
	}

	wg.Wait()
	fmt.Println()
}

func lockTimeoutExample(store kvstore.Store) {
	fmt.Println("3. 锁超时自动释放示例")
	fmt.Println("--------------------")

	ctx := context.Background()
	lockKey := "resource:timeout"

	// 创建短期锁
	lock1 := NewDistributedLock(store, lockKey, 1*time.Second)

	// 第一个进程获取锁
	acquired, err := lock1.Lock(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if acquired {
		fmt.Println("📝 第一个进程获取锁，模拟长时间操作...")
		time.Sleep(2 * time.Second) // 故意超过锁的TTL

		// 尝试释放锁（此时锁应该已经过期）
		err = lock1.Unlock(ctx)
		if err != nil {
			log.Printf("Error releasing lock: %v", err)
		}
	}

	// 第二个进程尝试获取锁
	lock2 := NewDistributedLock(store, lockKey, 3*time.Second)
	acquired, err = lock2.Lock(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if acquired {
		fmt.Println("🎉 第二个进程成功获取锁（第一个锁已过期）")
		performCriticalOperation(2, 500*time.Millisecond)
		err = lock2.Unlock(ctx)
		if err != nil {
			log.Printf("Error releasing lock: %v", err)
		}
	}

	fmt.Println()
}

func retryLockExample(store kvstore.Store) {
	fmt.Println("4. 带重试的锁获取示例")
	fmt.Println("--------------------")

	ctx := context.Background()
	lockKey := "resource:retry"

	// 第一个进程获取锁
	lock1 := NewDistributedLock(store, lockKey, 2*time.Second)
	acquired, err := lock1.Lock(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if acquired {
		// 在另一个协程中延迟释放锁
		go func() {
			time.Sleep(1500 * time.Millisecond)
			err := lock1.Unlock(ctx)
			if err != nil {
				log.Printf("Error releasing lock: %v", err)
			}
		}()

		// 第二个进程使用重试机制获取锁
		lock2 := NewDistributedLock(store, lockKey, 3*time.Second)
		acquired, err := lock2.TryLockWithRetry(ctx, 5, 400*time.Millisecond)
		if err != nil {
			log.Printf("Error in retry lock: %v", err)
			return
		}

		if acquired {
			performCriticalOperation(2, 500*time.Millisecond)
			err = lock2.Unlock(ctx)
			if err != nil {
				log.Printf("Error releasing lock: %v", err)
			}
		} else {
			fmt.Println("❌ 重试后仍未能获取锁")
		}
	}

	fmt.Println()
}

// 生产环境中的锁使用模式示例
func withLock(ctx context.Context, store kvstore.Store, lockKey string, operation func() error) error {
	lock := NewDistributedLock(store, lockKey, 30*time.Second)

	acquired, err := lock.TryLockWithRetry(ctx, 3, 1*time.Second)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}

	if !acquired {
		return fmt.Errorf("could not acquire lock for %s", lockKey)
	}

	defer func() {
		if unlockErr := lock.Unlock(ctx); unlockErr != nil {
			log.Printf("Failed to unlock %s: %v", lockKey, unlockErr)
		}
	}()

	return operation()
}
