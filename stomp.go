package queue

import (
	"sync"

	"github.com/go-stomp/stomp/v3"
)

// StompBackend provides stomp-based backend to manage queues.
// Suitable for multi-host, multi-process and multithreaded environment
type StompBackend struct {
	conn  *stomp.Conn
	codec Codec

	mu   sync.Mutex
	subs map[string]*stomp.Subscription
}

// NewStompBackend creates new StompBackend
func NewStompBackend(addr string, opts ...func(*stomp.Conn) error) (*StompBackend, error) {
	conn, err := stomp.Dial("tcp", addr, opts...)

	if err != nil {
		return nil, err
	}

	b := &StompBackend{conn: conn, subs: make(map[string]*stomp.Subscription)}
	return b.Codec(NewGOBCodec()), nil
}

// Codec sets codec to encode/decode objects in queues. GOBCodec is default.
func (b *StompBackend) Codec(c Codec) *StompBackend {
	b.codec = c
	return b
}

// Put adds value to the end of a queue.
func (b *StompBackend) Put(queueName string, value any) error {
	data, err := b.codec.Marshal(value)

	if err != nil {
		return err
	}

	return b.conn.Send(queueName, "application/octet-stream", data, stomp.SendOpt.Receipt)
}

// Get removes the first element from a queue and put it in the value pointed to by v.
func (b *StompBackend) Get(queueName string, v any) error {
	sub, err := b.subscription(queueName)

	if err != nil {
		return err
	}

	msg, ok := <-sub.C

	if !ok {
		return stomp.ErrCompletedSubscription
	}

	if msg.Err != nil {
		return msg.Err
	}

	return b.codec.Unmarshal(msg.Body, v)
}

func (b *StompBackend) RemoveQueue(queueName string) error {
	return nil
}

// Close disconnects the underlying STOMP connection, which removes all of its
// subscriptions on the broker.
func (b *StompBackend) Close() error {
	return b.conn.Disconnect()
}

// subscription returns a single long-lived subscription per queue. A shared
// subscription whose channel is drained by every consumer avoids the ACK and
// UNSUBSCRIBE races of subscribing per Get, which under concurrency tear down
// the connection or strand prefetched messages.
func (b *StompBackend) subscription(queueName string) (*stomp.Subscription, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if sub, ok := b.subs[queueName]; ok {
		return sub, nil
	}

	sub, err := b.conn.Subscribe(queueName, stomp.AckAuto)

	if err != nil {
		return nil, err
	}

	b.subs[queueName] = sub
	return sub, nil
}
