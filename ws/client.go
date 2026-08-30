package ws

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"github.com/evstrART/go_kit/logger"
)

type (
	Client struct {
		// clientID is a client (device/application) unique id.
		clientID string
		// The websocket connection.
		Conn *websocket.Conn
		// Buffered channel of outbound messages.
		WriteChan chan any
		ReadChan  chan []byte

		isClosed  atomic.Bool
		closeLock sync.Mutex

		ctxCancel context.CancelFunc

		cfg Config
	}
)

const (
	clientIDLabel = "client-id"
)

func NewClient(
	wsConn *websocket.Conn,
	clientID string,
	ctxCancel context.CancelFunc,
	cfg Config,
) *Client {
	cfg.setMissed()

	return &Client{
		clientID:  clientID,
		Conn:      wsConn,
		WriteChan: make(chan any, cfg.MaxWriteRequests),
		ReadChan:  make(chan []byte, cfg.MaxReadMessages),
		ctxCancel: ctxCancel,
		cfg:       cfg,
	}
}

func (c *Client) Read(ctx context.Context) {
	defer func() {
		logger.Info(ctx, "stop reading",
			clientIDLabel, c.clientID,
		)
		c.Close(ctx)
		close(c.ReadChan)
	}()

	c.Conn.SetReadLimit(c.cfg.MaxMessageSize)
	err := c.Conn.SetReadDeadline(time.Now().Add(c.cfg.PongWait))
	if err != nil {
		logger.Error(ctx, logger.P4, "error with setting read deadline: "+err.Error(),
			clientIDLabel, c.clientID,
		)
	}

	c.Conn.SetPongHandler(func(appData string) error {
		c.Conn.SetReadDeadline(time.Now().Add(c.cfg.PongWait)) //nolint // on error connection will be corrupted

		if c.cfg.PongHandler == nil {
			return nil
		}

		return c.cfg.PongHandler(appData)
	})

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			closeErr := &websocket.CloseError{}
			if errors.As(err, &closeErr) {
				logger.Debug(ctx, "error with closing: "+err.Error())

				break
			}

			logger.Error(ctx, logger.P4, "error with reading: "+err.Error(),
				clientIDLabel, c.clientID,
			)

			break
		}

		select {
		case <-ctx.Done():
			return
		case c.ReadChan <- message:
		}
	}
}

func (c *Client) Write(ctx context.Context) {
	ticker := time.NewTicker(c.cfg.PingPeriod)

	defer func() {
		ticker.Stop()
		logger.Info(ctx, "stop writing", clientIDLabel, c.clientID)
		c.Close(ctx)
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case message, ok := <-c.WriteChan:
			if !ok {
				logger.Error(ctx, logger.P4, "inbox was closed",
					clientIDLabel, c.clientID,
				)

				return
			}

			c.Conn.SetWriteDeadline(time.Now().Add(c.cfg.WriteWait)) //nolint // on error connection will be corrupted

			logger.Debug(ctx, "write message...", clientIDLabel, c.clientID)

			switch val := message.(type) {
			case string:
				err := c.Conn.WriteMessage(websocket.TextMessage, []byte(val))
				if err != nil {
					logger.Error(ctx, logger.P4, "error with write: "+err.Error(),
						clientIDLabel, c.clientID,
					)

					return
				}
			case []byte:
				err := c.Conn.WriteMessage(websocket.BinaryMessage, val)
				if err != nil {
					logger.Error(ctx, logger.P4, "error with write: "+err.Error(),
						clientIDLabel, c.clientID,
					)

					return
				}
			default:
				logger.Debug(ctx, "unknown message type. Expected []byte or string",
					clientIDLabel, c.clientID,
				)
			}

		case <-ticker.C:
			var appData []byte
			if c.cfg.PingDataGenerator != nil {
				appData = []byte(c.cfg.PingDataGenerator())
			}

			if err := c.Conn.WriteControl(websocket.PingMessage, appData, time.Now().Add(c.cfg.WriteWait)); err != nil {
				logger.Error(ctx, logger.P4,
					"error with writing ping: "+err.Error(),
					clientIDLabel, c.clientID,
				)

				return
			}
		}
	}
}

func (c *Client) Close(ctx context.Context) {
	c.closeLock.Lock()
	defer c.closeLock.Unlock()

	if c.isClosed.Load() {
		return
	}

	logger.Debug(ctx, "closing connection...", clientIDLabel, c.clientID)
	c.isClosed.Store(true)
	c.ctxCancel()

	err := c.Conn.WriteControl(websocket.CloseMessage, nil, time.Now().Add(c.cfg.CloseWait))
	if err != nil {
		if !errors.Is(err, websocket.ErrCloseSent) {
			logger.Error(ctx, logger.P4,
				"error with sending close message: "+err.Error(),
				clientIDLabel, c.clientID,
			)
		}
	}

	err = c.Conn.Close()
	if err != nil {
		logger.Error(ctx, logger.P4,
			"error with closing websocket connection: "+err.Error(),
			clientIDLabel, c.clientID,
		)
	}

	logger.Info(ctx, "success connection closing", clientIDLabel, c.clientID)
}
