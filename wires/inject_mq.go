package wires

import (
	"context"

	"github.com/google/wire"
	"github.com/urfave/cli/v2"

	"github.com/evstrART/go_kit/mq"
)

var (
	MQHost = "mq-host"
)

var MQHostFlag = &cli.StringFlag{
	Name:    MQHost,
	Usage:   "RabbitMQ host",
	EnvVars: []string{"MQ_HOST"},
}

var MQSet = wire.NewSet(
	ProvideMQClient,
)

func ProvideMQClient(appCtx context.Context, c *cli.Context) (*mq.Client, error) {
	host := c.String(MQHost)
	if host == "" {
		return nil, ErrNotProvided(MQHost)
	}
	client := mq.NewClient(host)
	err := client.Connect(appCtx)

	return client, err
}
