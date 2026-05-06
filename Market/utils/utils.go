package utils

import (
	"sync"
	"time"
)

const (
	epoch          = int64(1577808000000) // 起始时间戳 2020-01-01 00:00:00
	nodeIDBits     = uint64(10)           // 节点ID所占位数
	sequenceBits   = uint64(12)           // 序列号所占位数
	nodeIDMax      = int64(-1 ^ (-1 << nodeIDBits))
	sequenceMask   = int64(-1 ^ (-1 << sequenceBits))
	nodeIDShift    = sequenceBits
	timestampShift = sequenceBits + nodeIDBits
)

type Snowflake struct {
	mu        sync.Mutex
	timestamp int64
	nodeID    int64
	sequence  int64
}

var snowflake *Snowflake

func init() {
	snowflake = &Snowflake{
		nodeID: 1, // 节点ID，可配置
	}
}

// NextID 生成下一个ID
func (s *Snowflake) NextID() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli()
	if now < epoch {
		return 0
	}

	if s.timestamp == now {
		s.sequence = (s.sequence + 1) & sequenceMask
		if s.sequence == 0 {
			for now <= s.timestamp {
				now = time.Now().UnixMilli()
			}
		}
	} else {
		s.sequence = 0
	}

	s.timestamp = now
	id := ((now - epoch) << timestampShift) | (s.nodeID << nodeIDShift) | s.sequence
	return uint64(id)
}

// GenID 生成唯一ID
func GenID() uint64 {
	return snowflake.NextID()
}
