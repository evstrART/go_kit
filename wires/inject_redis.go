package wires

import (
	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/redis"
)

var (
	UseLocalRedis     = "use-local-redis"
	RedisLocalHost    = "redis-host"
	RedisMasterName   = "redis-master-name"
	RedisDB           = "redis-db"
	RedisSentinelsURL = "redis-sentinels-url"
)

var (
	UseLocalRedisFlags = &cli.BoolFlag{
		Name:    UseLocalRedis,
		Usage:   "use local redis",
		EnvVars: []string{"USE_LOCAL_REDIS"},
	}

	RedisLocalHostFlag = &cli.StringFlag{
		Name:    RedisLocalHost,
		Usage:   "local redis host",
		EnvVars: []string{"REDIS_LOCAL_HOST"},
	}

	RedisMasterNameFlag = &cli.StringFlag{
		Name:    RedisMasterName,
		Usage:   "redis master name",
		EnvVars: []string{"REDIS_MASTER_NAME"},
	}

	RedisDBFlag = &cli.IntFlag{
		Name:    RedisDB,
		Usage:   "redis db",
		EnvVars: []string{"REDIS_DB"},
	}

	RedisSentinelsURLFlag = &cli.StringSliceFlag{
		Name:    RedisSentinelsURL,
		Usage:   "redis sentinels url",
		EnvVars: []string{"REDIS_SENTINELS_URL"},
	}
)

func ProvideRedisClient(c *cli.Context) (*redis.Client, error) {
	if c.Bool(UseLocalRedis) {
		return redis.NewClientWithoutSentinel(
			redis.SingleInstanceConfig{
				BaseRedisConfig: redis.BaseRedisConfig{
					DB:                    c.Int(RedisDB),
					ContextTimeoutEnabled: redis.DefaultContextTimeoutEnabled,
				},
				URL: c.String(RedisLocalHost),
			},
		)
	}

	return redis.NewClient(
		redis.SentinelConfig{
			MasterName:    c.String(RedisMasterName),
			SentinelAddrs: c.StringSlice(RedisSentinelsURL),
			BaseRedisConfig: redis.BaseRedisConfig{
				DB: c.Int(RedisDB),
			},
		},
	)
}
