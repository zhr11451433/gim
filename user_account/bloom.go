package user_account

import (
	"context"
	"hash/fnv"

	"github.com/redis/go-redis/v9"
)

const (
	//bloomKey 布隆过滤器在 Redis 中的名称
	bloomKey = "gim:bloom:usernames"
	//bloomBitSize 位数组的总大小
	bloomBitSize = uint64(1 << 20) // 1,048,576 bits ≈ 128KB，存 10 万个用户名误判率 < 1%
	//bloomHashCount 每个用户名需要计算出 7 个哈希位置
	bloomHashCount = uint64(7) // 哈希函数个数 k
)

// NameFilter 用户名存在性过滤器接口
type NameFilter interface {
	Add(ctx context.Context, name string) error
	AddBatch(ctx context.Context, names []string) error
	MightContain(ctx context.Context, name string) (bool, error)
}

var _ NameFilter = (*RedisBloomFilter)(nil)

type RedisBloomFilter struct {
	rdb       *redis.Client
	key       string
	bitSize   uint64
	hashCount uint64
}

func NewRedisBloomFilter(rdb *redis.Client) *RedisBloomFilter {
	return &RedisBloomFilter{
		rdb:       rdb,
		key:       bloomKey,
		bitSize:   bloomBitSize,
		hashCount: bloomHashCount,
	}
}

// offsets 用双重哈希（Kirsch-Mizzenmast her 优化）把一个字符串映射成 k 个 bit 位置
func (f *RedisBloomFilter) offsets(item string) []int64 {
	h1 := fnv.New64a()
	_, _ = h1.Write([]byte(item))
	sum1 := h1.Sum64()

	h2 := fnv.New64()
	_, _ = h2.Write([]byte(item))
	sum2 := h2.Sum64()
	if sum2 == 0 {
		sum2 = 1 // 防止步长为 0 导致 k 个位置全部重合
	}

	res := make([]int64, f.hashCount)
	for i := uint64(0); i < f.hashCount; i++ {
		// 先用 uint64 取模确保非负，再转 int64 给 Redis SETBIT/GETBIT 使用
		res[i] = int64((sum1 + i*sum2) % f.bitSize)
	}
	return res
}

// Add 将单个用户名写入布隆过滤器
func (f *RedisBloomFilter) Add(ctx context.Context, name string) error {
	return f.AddBatch(ctx, []string{name})
}

// AddBatch 批量写入（启动预热时一次 Pipeline 发完，避免逐条请求网络耗时）
func (f *RedisBloomFilter) AddBatch(ctx context.Context, names []string) error {
	if len(names) == 0 {
		return nil
	}
	pipe := f.rdb.Pipeline()
	for _, name := range names {
		for _, offset := range f.offsets(name) {
			pipe.SetBit(ctx, f.key, offset, 1)
		}
	}
	_, err := pipe.Exec(ctx)
	return err
}

// MightContain 判断用户名是否可能存在：false = 100%不存在；true = 可能存在（需回查 DB）
func (f *RedisBloomFilter) MightContain(ctx context.Context, name string) (bool, error) {
	offsets := f.offsets(name)
	pipe := f.rdb.Pipeline()
	cmds := make([]*redis.IntCmd, len(offsets))
	for i, offset := range offsets {
		cmds[i] = pipe.GetBit(ctx, f.key, offset)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return false, err
	}
	for _, cmd := range cmds {
		if cmd.Val() == 0 {
			return false, nil // 只要有一位为 0，就绝对不存在
		}
	}
	return true, nil
}
