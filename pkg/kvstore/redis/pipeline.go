package redis

import (
	"context"
	"time"

	"github.com/pkg/errors"
	goredis "github.com/redis/go-redis/v9"

	"github.com/caryxiao/ddt-go/pkg/kvstore"
)

// RedisPipeline Redis 管道实现
type RedisPipeline struct {
	pipe       goredis.Pipeliner
	serializer kvstore.Serializer
	commands   []pipelineCommand
}

// pipelineCommand 管道命令
type pipelineCommand struct {
	cmd    interface{}
	result kvstore.Result
}

// NewRedisPipeline 创建新的 Redis 管道
func NewRedisPipeline(client goredis.UniversalClient, serializer kvstore.Serializer) *RedisPipeline {
	return &RedisPipeline{
		pipe:       client.Pipeline(),
		serializer: serializer,
		commands:   make([]pipelineCommand, 0),
	}
}

// Get 管道获取操作
func (p *RedisPipeline) Get(key string) *kvstore.StringResult {
	result := &kvstore.StringResult{}
	cmd := p.pipe.Get(context.Background(), key)

	p.commands = append(p.commands, pipelineCommand{
		cmd:    cmd,
		result: result,
	})

	return result
}

// Set 管道设置操作
func (p *RedisPipeline) Set(key, value string) *kvstore.StatusResult {
	result := &kvstore.StatusResult{}
	cmd := p.pipe.Set(context.Background(), key, value, 0)

	p.commands = append(p.commands, pipelineCommand{
		cmd:    cmd,
		result: result,
	})

	return result
}

// SetWithTTL 管道设置操作（带TTL）
func (p *RedisPipeline) SetWithTTL(key, value string, ttl time.Duration) *kvstore.StatusResult {
	result := &kvstore.StatusResult{}
	cmd := p.pipe.Set(context.Background(), key, value, ttl)

	p.commands = append(p.commands, pipelineCommand{
		cmd:    cmd,
		result: result,
	})

	return result
}

// Del 管道删除操作
func (p *RedisPipeline) Del(keys ...string) *kvstore.IntResult {
	result := &kvstore.IntResult{}
	cmd := p.pipe.Del(context.Background(), keys...)

	p.commands = append(p.commands, pipelineCommand{
		cmd:    cmd,
		result: result,
	})

	return result
}

// Exists 管道存在性检查操作
func (p *RedisPipeline) Exists(keys ...string) *kvstore.IntResult {
	result := &kvstore.IntResult{}
	cmd := p.pipe.Exists(context.Background(), keys...)

	p.commands = append(p.commands, pipelineCommand{
		cmd:    cmd,
		result: result,
	})

	return result
}

// Increment 管道递增操作
func (p *RedisPipeline) Increment(key string, delta int64) *kvstore.IntResult {
	result := &kvstore.IntResult{}
	cmd := p.pipe.IncrBy(context.Background(), key, delta)

	p.commands = append(p.commands, pipelineCommand{
		cmd:    cmd,
		result: result,
	})

	return result
}

// Write 管道写入对象操作
func (p *RedisPipeline) Write(key string, obj interface{}, ttl ...time.Duration) *kvstore.StatusResult {
	result := &kvstore.StatusResult{}

	// 预先序列化对象
	data, err := p.serializer.Marshal(obj)
	if err != nil {
		result = &kvstore.StatusResult{}
		// 设置错误到结果中
		*result = kvstore.StatusResult{}
		return result
	}

	parsedTTL := kvstore.ParseTTL(ttl...)
	cmd := p.pipe.Set(context.Background(), key, string(data), parsedTTL)

	p.commands = append(p.commands, pipelineCommand{
		cmd:    cmd,
		result: result,
	})

	return result
}

// Exec 执行管道中的所有操作
func (p *RedisPipeline) Exec(ctx context.Context) error {
	if len(p.commands) == 0 {
		return kvstore.ErrPipelineEmpty
	}

	// 执行管道
	cmds, err := p.pipe.Exec(ctx)
	if err != nil && !errors.Is(err, goredis.Nil) {
		return errors.Wrap(err, "redis pipeline exec failed")
	}

	// 处理结果
	for i, cmd := range cmds {
		if i >= len(p.commands) {
			break
		}

		pipeCmd := p.commands[i]
		p.processCommandResult(cmd, pipeCmd)
	}

	return nil
}

// Discard 丢弃管道中的所有操作
func (p *RedisPipeline) Discard() {
	p.pipe.Discard()
	p.commands = p.commands[:0]
}

// processCommandResult 处理命令结果
func (p *RedisPipeline) processCommandResult(cmd goredis.Cmder, pipeCmd pipelineCommand) {
	switch result := pipeCmd.result.(type) {
	case *kvstore.StringResult:
		if strCmd, ok := cmd.(*goredis.StringCmd); ok {
			val, err := strCmd.Result()
			if err != nil {
				if errors.Is(err, goredis.Nil) {
					result.SetValue("")
					result.SetError(kvstore.ErrKeyNotFound)
				} else {
					result.SetValue("")
					result.SetError(err)
				}
			} else {
				result.SetValue(val)
				result.SetError(nil)
			}
		}

	case *kvstore.StatusResult:
		if statusCmd, ok := cmd.(*goredis.StatusCmd); ok {
			result.SetError(statusCmd.Err())
		}

	case *kvstore.IntResult:
		if intCmd, ok := cmd.(*goredis.IntCmd); ok {
			val, err := intCmd.Result()
			if err != nil {
				result.SetValue(0)
				result.SetError(err)
			} else {
				result.SetValue(val)
				result.SetError(nil)
			}
		}
	}
}
