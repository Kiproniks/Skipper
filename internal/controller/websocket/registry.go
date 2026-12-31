package websocket

import (
	"context"
	"log/slog"
	"sync"
	"time"

	ws "github.com/gorilla/websocket"
)

type LastSeenRecorder interface {
	RecordLastSeen(ctx context.Context, userID uint, lastSeenAt time.Time) error
}

type Registry struct {
	mu        sync.Mutex
	sessions  map[uint]map[*connection]struct{}
	users     map[uint]map[*connection]struct{}
	closed    bool
	lifecycle sync.WaitGroup
	lastSeen  LastSeenRecorder
}

func NewRegistry(lastSeen LastSeenRecorder) *Registry {
	return &Registry{
		sessions: make(map[uint]map[*connection]struct{}),
		users:    make(map[uint]map[*connection]struct{}),
		lastSeen: lastSeen,
	}
}

func (r *Registry) add(conn *connection) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return false
	}
	if r.sessions[conn.session.SessionID] == nil {
		r.sessions[conn.session.SessionID] = make(map[*connection]struct{})
	}
	if r.users[conn.session.UserID] == nil {
		r.users[conn.session.UserID] = make(map[*connection]struct{})
	}
	r.sessions[conn.session.SessionID][conn] = struct{}{}
	r.users[conn.session.UserID][conn] = struct{}{}
	r.lifecycle.Add(1)
	return true
}

func (r *Registry) activate(conn *connection) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	select {
	case <-conn.closing:
		return
	default:
		conn.active = true
	}
}

func (r *Registry) IsOnline(userID uint) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.hasActiveConnectionLocked(userID)
}

func (r *Registry) hasActiveConnectionLocked(userID uint) bool {
	for conn := range r.users[userID] {
		if conn.active {
			return true
		}
	}
	return false
}

func (r *Registry) remove(conn *connection) {
	defer r.lifecycle.Done()
	userID := conn.session.UserID
	r.mu.Lock()
	delete(r.sessions[conn.session.SessionID], conn)
	delete(r.users[userID], conn)
	if len(r.sessions[conn.session.SessionID]) == 0 {
		delete(r.sessions, conn.session.SessionID)
	}
	if len(r.users[userID]) == 0 {
		delete(r.users, userID)
	}
	var lastSeenAt time.Time
	if conn.active && !r.hasActiveConnectionLocked(userID) {
		lastSeenAt = time.Now().UTC()
	}
	close(conn.done)
	r.mu.Unlock()

	if !lastSeenAt.IsZero() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := r.lastSeen.RecordLastSeen(ctx, userID, lastSeenAt)
		if err != nil {
			slog.Error("record websocket disconnect", "user_id", userID, "error", err)
		}
	}
}

func (r *Registry) CloseSession(sessionID uint) {
	r.mu.Lock()
	connections := make([]*connection, 0, len(r.sessions[sessionID]))
	for connection := range r.sessions[sessionID] {
		connections = append(connections, connection)
	}
	r.mu.Unlock()
	for _, connection := range connections {
		connection.requestClose(statusSessionRevoked, "session ended")
	}
}

func (r *Registry) CloseUser(userID uint) {
	r.mu.Lock()
	connections := make([]*connection, 0, len(r.users[userID]))
	for connection := range r.users[userID] {
		connections = append(connections, connection)
	}
	r.mu.Unlock()
	for _, connection := range connections {
		connection.requestClose(statusSessionRevoked, "account disabled")
	}
}

func (r *Registry) Close() {
	r.mu.Lock()
	r.closed = true
	var connections []*connection
	for _, session := range r.sessions {
		for connection := range session {
			connections = append(connections, connection)
		}
	}
	r.mu.Unlock()
	for _, connection := range connections {
		connection.requestClose(ws.CloseGoingAway, "server stopping")
	}
	r.lifecycle.Wait()
}
