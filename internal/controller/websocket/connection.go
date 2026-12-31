package websocket

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"skipper-backend/internal/domain"
	domainauth "skipper-backend/internal/domain/auth"

	ws "github.com/gorilla/websocket"
	"golang.org/x/time/rate"
)

const (
	statusAccessExpired  = 4001
	statusSessionRevoked = 4003
)

type closeRequest struct {
	status int
	reason string
}

type connection struct {
	socket       *ws.Conn
	session      domain.WebSocketSession
	active       bool
	closeSignal  chan closeRequest
	closing      chan struct{}
	done         chan struct{}
	closeOnce    sync.Once
	pingInterval time.Duration
	pongTimeout  time.Duration
	pongMu       sync.Mutex
	pongPayload  string
	pongSignal   chan struct{}
	commands     chan []byte
	outgoing     chan []byte
	limiter      *rate.Limiter
}

func newConnection(socket *ws.Conn, session domain.WebSocketSession) *connection {
	return &connection{
		socket:       socket,
		session:      session,
		closeSignal:  make(chan closeRequest, 1),
		closing:      make(chan struct{}),
		done:         make(chan struct{}),
		pingInterval: 25 * time.Second,
		pongTimeout:  10 * time.Second,
		pongSignal:   make(chan struct{}, 1),
		commands:     make(chan []byte, 32),
		outgoing:     make(chan []byte, 64),
		limiter:      rate.NewLimiter(20, 20),
	}
}

func (c *connection) requestClose(status int, reason string) {
	c.closeOnce.Do(func() {
		close(c.closing)
		c.closeSignal <- closeRequest{status: status, reason: reason}
	})
}

func (c *connection) run(handler *Handler, sessionExpiresAt time.Time) {
	ctx, cancel := context.WithCancel(context.Background())
	c.socket.SetReadLimit(32 * 1024)
	c.socket.SetPongHandler(c.handlePong)
	var workers sync.WaitGroup
	readDone := make(chan struct{})
	workers.Add(5)
	go func() {
		defer workers.Done()
		defer cancel()
		defer close(readDone)
		c.read(ctx)
	}()
	go func() {
		defer workers.Done()
		c.ping(ctx)
	}()
	go func() {
		defer workers.Done()
		c.watchSession(ctx, handler.service, sessionExpiresAt)
	}()
	go func() {
		defer workers.Done()
		defer cancel()
		c.write(ctx)
	}()
	go func() {
		defer workers.Done()
		c.processCommands(ctx, handler)
	}()
	defer func() {
		cancel()
		_ = c.socket.Close()
		workers.Wait()
	}()

	expiry := time.NewTimer(time.Until(c.session.AccessExpiresAt))
	defer expiry.Stop()
	select {
	case <-ctx.Done():
		return
	case <-expiry.C:
		cancel()
		err := c.writeClose(statusAccessExpired, "access token expired")
		if err != nil {
			return
		}
	case request := <-c.closeSignal:
		cancel()
		err := c.writeClose(request.status, request.reason)
		if err != nil {
			return
		}
	}
	closeTimeout := time.NewTimer(5 * time.Second)
	defer closeTimeout.Stop()
	select {
	case <-readDone:
	case <-closeTimeout.C:
	}
}

func (c *connection) read(ctx context.Context) {
	for {
		messageType, payload, err := c.socket.ReadMessage()
		if err != nil {
			return
		}
		if ctx.Err() != nil {
			continue
		}
		if messageType != ws.TextMessage {
			c.requestClose(ws.CloseUnsupportedData, "text messages are required")
			continue
		}
		if !c.limiter.Allow() {
			c.commandFailed(commandRequestID(payload), errCommandRateLimited)
			continue
		}
		select {
		case c.commands <- payload:
		default:
			c.commandFailed(commandRequestID(payload), errCommandRateLimited)
		}
	}
}

func (c *connection) writeClose(status int, reason string) error {
	return c.socket.WriteControl(ws.CloseMessage, ws.FormatCloseMessage(status, reason), time.Now().Add(5*time.Second))
}

func (c *connection) handlePong(payload string) error {
	c.pongMu.Lock()
	defer c.pongMu.Unlock()
	if payload == c.pongPayload && payload != "" {
		select {
		case c.pongSignal <- struct{}{}:
		default:
		}
	}
	return nil
}

func (c *connection) ping(ctx context.Context) {
	ticker := time.NewTicker(c.pingInterval)
	defer ticker.Stop()
	var sequence uint64
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sequence++
			err := c.waitPong(ctx, strconv.FormatUint(sequence, 10))
			if err != nil {
				c.requestClose(ws.CloseGoingAway, "connection timeout")
				return
			}
		}
	}
}

func (c *connection) waitPong(ctx context.Context, payload string) error {
	c.pongMu.Lock()
	c.pongPayload = payload
	select {
	case <-c.pongSignal:
	default:
	}
	c.pongMu.Unlock()
	defer func() {
		c.pongMu.Lock()
		c.pongPayload = ""
		c.pongMu.Unlock()
	}()

	deadline := time.Now().Add(c.pongTimeout)
	err := c.socket.WriteControl(ws.PingMessage, []byte(payload), deadline)
	if err != nil {
		return err
	}
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return context.DeadlineExceeded
	case <-c.pongSignal:
		return nil
	}
}

func (c *connection) watchSession(ctx context.Context, service *domainauth.Service, expiresAt time.Time) {
	timer := time.NewTimer(time.Until(expiresAt))
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			currentExpiry, err := service.CheckWebSocketSession(checkCtx, domainauth.WebSocketSessionInput{
				UserID:    c.session.UserID,
				SessionID: c.session.SessionID,
			})
			cancel()
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				status := ws.CloseInternalServerErr
				reason := "session check failed"
				if errors.Is(err, domain.ErrUnauthorized) {
					status = statusSessionRevoked
					reason = "session ended"
				}
				c.requestClose(status, reason)
				return
			}
			timer.Reset(time.Until(currentExpiry))
		}
	}
}
