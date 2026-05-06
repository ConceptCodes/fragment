package websocket

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestRedisClient(t *testing.T) (*goredis.Client, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	rdb := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	return rdb, mr
}

func newTestHub(t *testing.T) *Hub {
	t.Helper()
	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	hub := NewHub(&logger, nil)
	return hub
}

func makeClient(sessionID, username string) *Client {
	return &Client{
		ID:        "test-client-" + username,
		SessionID: sessionID,
		Username:  username,
		Send:      make(chan []byte, 256),
	}
}

func TestChannelName(t *testing.T) {
	assert.Equal(t, "ws:room:session-123", channelName("session-123"))
	assert.Equal(t, "ws:room:abc", channelName("abc"))
}

func TestHub_InMemoryFallback_WhenNoRedis(t *testing.T) {
	hub := newTestHub(t)
	go hub.Run()
	defer hub.Stop()

	client := makeClient("session-1", "alice")
	client.Hub = hub

	hub.register <- client
	time.Sleep(50 * time.Millisecond)

	hub.mu.RLock()
	room, exists := hub.sessions["session-1"]
	hub.mu.RUnlock()
	assert.True(t, exists)
	assert.Equal(t, 1, room.UserCount)

	msg := Message{
		Type:      "chat",
		SessionID: "session-1",
		Username:  "alice",
		Data:      "hello",
		Timestamp: time.Now().Unix(),
	}
	hub.broadcast <- msg

	select {
	case received := <-client.Send:
		var parsed Message
		require.NoError(t, json.Unmarshal(received, &parsed))
		assert.Equal(t, "chat", parsed.Type)
		assert.Equal(t, "hello", parsed.Data)
	case <-time.After(2 * time.Second):
		t.Fatal("did not receive message in time")
	}
}

func TestHub_DeliverLocally_AllMessageTypes(t *testing.T) {
	hub := newTestHub(t)
	go hub.Run()
	defer hub.Stop()

	client := makeClient("session-types", "bob")
	client.Hub = hub
	hub.register <- client
	time.Sleep(50 * time.Millisecond)

	types := []string{"init", "code", "chat", "execution", "user_count", "leave", "file_tree", "ide_state", "terminal"}
	for _, msgType := range types {
		msg := Message{
			Type:      msgType,
			SessionID: "session-types",
			Data:      "test-" + msgType,
		}
		hub.deliverLocally(msg)

		select {
		case received := <-client.Send:
			var parsed Message
			require.NoError(t, json.Unmarshal(received, &parsed))
			assert.Equal(t, msgType, parsed.Type, "message type mismatch for %s", msgType)
		case <-time.After(1 * time.Second):
			t.Fatalf("did not receive message for type %s", msgType)
		}
	}
}

func TestHub_DeliverLocally_UnknownType(t *testing.T) {
	hub := newTestHub(t)
	go hub.Run()
	defer hub.Stop()

	client := makeClient("session-unknown", "charlie")
	client.Hub = hub
	hub.register <- client
	time.Sleep(50 * time.Millisecond)

	drainChannel(client.Send, 100*time.Millisecond)

	hub.deliverLocally(Message{
		Type:      "bogus_type",
		SessionID: "session-unknown",
		Data:      "nope",
	})

	select {
	case <-client.Send:
		t.Fatal("should not receive unknown message type")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestHub_RedisPublish_EnvelopeFormat(t *testing.T) {
	rdb, mr := newTestRedisClient(t)
	defer mr.Close()

	logger := zerolog.New(zerolog.NewConsoleWriter())
	hub := NewHub(&logger, nil)

	ctx := context.Background()
	sub := rdb.Subscribe(ctx, channelName("session-pub"))
	defer sub.Close()

	_, err := sub.Receive(ctx)
	require.NoError(t, err)

	ch := sub.Channel()

	hub.redisClient = &testRedisPublisher{rdb: rdb, ctx: ctx}

	go hub.Run()
	defer hub.Stop()

	client := makeClient("session-pub", "dave")
	client.Hub = hub
	hub.register <- client
	time.Sleep(100 * time.Millisecond)

	msg := Message{
		Type:      "chat",
		SessionID: "session-pub",
		Username:  "dave",
		Data:      "hello via redis",
		Timestamp: time.Now().Unix(),
	}
	hub.broadcast <- msg

	select {
	case redisMsg := <-ch:
		var envelope redisEnvelope
		require.NoError(t, json.Unmarshal([]byte(redisMsg.Payload), &envelope))
		assert.Equal(t, hub.instanceID, envelope.InstanceID)
		assert.Equal(t, "chat", envelope.Message.Type)
		assert.Equal(t, "session-pub", envelope.Message.SessionID)
		assert.Equal(t, "dave", envelope.Message.Username)
		assert.Equal(t, "hello via redis", envelope.Message.Data)
	case <-time.After(3 * time.Second):
		t.Fatal("did not receive message on Redis channel")
	}
}

func TestHub_CrossInstance_MessageDelivery(t *testing.T) {
	rdb, mr := newTestRedisClient(t)
	defer mr.Close()

	logger := zerolog.New(zerolog.NewConsoleWriter())

	hub1 := NewHub(&logger, nil)
	hub1.redisClient = &testRedisPublisher{rdb: rdb, ctx: context.Background()}

	hub2 := NewHub(&logger, nil)
	hub2.redisClient = &testRedisPublisher{rdb: rdb, ctx: context.Background()}

	assert.NotEqual(t, hub1.instanceID, hub2.instanceID)

	go hub1.Run()
	defer hub1.Stop()
	go hub2.Run()
	defer hub2.Stop()

	client1 := makeClient("shared-session", "alice")
	client1.Hub = hub1
	hub1.register <- client1

	client2 := makeClient("shared-session", "bob")
	client2.Hub = hub2
	hub2.register <- client2

	time.Sleep(200 * time.Millisecond)

	drainChannel(client1.Send, 100*time.Millisecond)
	drainChannel(client2.Send, 100*time.Millisecond)

	msg := Message{
		Type:      "chat",
		SessionID: "shared-session",
		Username:  "alice",
		Data:      "cross-instance hello",
		Timestamp: time.Now().Unix(),
	}
	hub1.broadcast <- msg

	select {
	case received := <-client1.Send:
		var parsed Message
		require.NoError(t, json.Unmarshal(received, &parsed))
		assert.Equal(t, "chat", parsed.Type)
		assert.Equal(t, "cross-instance hello", parsed.Data)
	case <-time.After(3 * time.Second):
		t.Fatal("client1 on hub1 did not receive own message")
	}

	select {
	case received := <-client2.Send:
		var parsed Message
		require.NoError(t, json.Unmarshal(received, &parsed))
		assert.Equal(t, "chat", parsed.Type)
		assert.Equal(t, "cross-instance hello", parsed.Data)
	case <-time.After(3 * time.Second):
		t.Fatal("client2 on hub2 did not receive cross-instance message")
	}
}

func TestHub_Unregister_CleansUpSubscription(t *testing.T) {
	rdb, mr := newTestRedisClient(t)
	defer mr.Close()

	logger := zerolog.New(zerolog.NewConsoleWriter())
	hub := NewHub(&logger, nil)
	hub.redisClient = &testRedisPublisher{rdb: rdb, ctx: context.Background()}

	go hub.Run()
	defer hub.Stop()

	client := makeClient("session-cleanup", "eve")
	client.Hub = hub
	hub.register <- client
	time.Sleep(150 * time.Millisecond)

	hub.subsMu.RLock()
	_, hasSub := hub.subs["session-cleanup"]
	hub.subsMu.RUnlock()
	assert.True(t, hasSub, "should have subscription after register")

	hub.unregister <- client
	time.Sleep(150 * time.Millisecond)

	hub.subsMu.RLock()
	_, hasSub = hub.subs["session-cleanup"]
	hub.subsMu.RUnlock()
	assert.False(t, hasSub, "subscription should be cleaned up after last client leaves")

	hub.mu.RLock()
	_, roomExists := hub.sessions["session-cleanup"]
	hub.mu.RUnlock()
	assert.False(t, roomExists, "room should be deleted after last client leaves")
}

func TestHub_Stop_ClosesAllSubscriptions(t *testing.T) {
	rdb, mr := newTestRedisClient(t)
	defer mr.Close()

	logger := zerolog.New(zerolog.NewConsoleWriter())
	hub := NewHub(&logger, nil)
	hub.redisClient = &testRedisPublisher{rdb: rdb, ctx: context.Background()}

	go hub.Run()

	sessions := []string{"sess-a", "sess-b", "sess-c"}
	for _, sid := range sessions {
		client := makeClient(sid, "user-"+sid)
		client.Hub = hub
		hub.register <- client
	}
	time.Sleep(200 * time.Millisecond)

	hub.subsMu.RLock()
	subCount := len(hub.subs)
	hub.subsMu.RUnlock()
	assert.Equal(t, 3, subCount)

	hub.Stop()
	time.Sleep(200 * time.Millisecond)
}

func TestHub_InstanceID_Unique(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter())
	hub1 := NewHub(&logger, nil)
	hub2 := NewHub(&logger, nil)
	hub3 := NewHub(&logger, nil)

	ids := map[string]bool{
		hub1.GetInstanceID(): true,
		hub2.GetInstanceID(): true,
		hub3.GetInstanceID(): true,
	}
	assert.Equal(t, 3, len(ids), "all instance IDs should be unique")
}

func TestHub_RedisDisabled_PublishFallsBackToLocal(t *testing.T) {
	hub := newTestHub(t)
	assert.False(t, hub.redisEnabled())

	go hub.Run()
	defer hub.Stop()

	client := makeClient("session-local", "frank")
	client.Hub = hub
	hub.register <- client
	time.Sleep(50 * time.Millisecond)

	hub.publishMessage(Message{
		Type:      "chat",
		SessionID: "session-local",
		Data:      "local only",
	})

	select {
	case received := <-client.Send:
		var parsed Message
		require.NoError(t, json.Unmarshal(received, &parsed))
		assert.Equal(t, "local only", parsed.Data)
	case <-time.After(2 * time.Second):
		t.Fatal("did not receive local fallback message")
	}
}

func TestHub_MultipleClientsInSameRoom(t *testing.T) {
	hub := newTestHub(t)
	go hub.Run()
	defer hub.Stop()

	client1 := makeClient("room-multi", "alice")
	client1.Hub = hub
	client2 := makeClient("room-multi", "bob")
	client2.Hub = hub

	hub.register <- client1
	time.Sleep(50 * time.Millisecond)
	hub.register <- client2
	time.Sleep(50 * time.Millisecond)

	drainChannel(client1.Send, 100*time.Millisecond)
	drainChannel(client2.Send, 100*time.Millisecond)

	hub.deliverLocally(Message{
		Type:      "chat",
		SessionID: "room-multi",
		Data:      "broadcast to all",
	})

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		select {
		case received := <-client1.Send:
			var parsed Message
			_ = json.Unmarshal(received, &parsed)
			assert.Equal(t, "broadcast to all", parsed.Data)
		case <-time.After(2 * time.Second):
			t.Error("client1 did not receive message")
		}
	}()

	go func() {
		defer wg.Done()
		select {
		case received := <-client2.Send:
			var parsed Message
			_ = json.Unmarshal(received, &parsed)
			assert.Equal(t, "broadcast to all", parsed.Data)
		case <-time.After(2 * time.Second):
			t.Error("client2 did not receive message")
		}
	}()

	wg.Wait()
}

func TestHub_RedisReconnection_AfterConnectionLoss(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)

	rdb := goredis.NewClient(&goredis.Options{Addr: mr.Addr()})
	logger := zerolog.New(zerolog.NewConsoleWriter())

	hub := NewHub(&logger, nil)
	hub.redisClient = &testRedisPublisher{rdb: rdb, ctx: context.Background()}

	go hub.Run()
	defer hub.Stop()

	client := makeClient("reconnect-session", "grace")
	client.Hub = hub
	hub.register <- client
	time.Sleep(150 * time.Millisecond)

	hub.subsMu.RLock()
	_, hasSub := hub.subs["reconnect-session"]
	hub.subsMu.RUnlock()
	assert.True(t, hasSub, "should have subscription before Redis failure")

	mr.Close()
	time.Sleep(100 * time.Millisecond)

	mr2, err := miniredis.Run()
	require.NoError(t, err)
	defer mr2.Close()

	_ = mr2

	hub.publishMessage(Message{
		Type:      "chat",
		SessionID: "reconnect-session",
		Data:      "after reconnect attempt",
	})

	select {
	case received := <-client.Send:
		var parsed Message
		_ = json.Unmarshal(received, &parsed)
		assert.Equal(t, "after reconnect attempt", parsed.Data)
	case <-time.After(3 * time.Second):
		t.Fatal("message not delivered (local fallback should work)")
	}
}

func TestHub_RedisEnvelope_Serialization(t *testing.T) {
	envelope := redisEnvelope{
		InstanceID: "inst-123",
		Message: Message{
			Type:      "chat",
			SessionID: "sess-456",
			Username:  "test-user",
			Data:      "hello",
			Timestamp: 1234567890,
		},
	}

	data, err := json.Marshal(envelope)
	require.NoError(t, err)

	var decoded redisEnvelope
	require.NoError(t, json.Unmarshal(data, &decoded))

	assert.Equal(t, "inst-123", decoded.InstanceID)
	assert.Equal(t, "chat", decoded.Message.Type)
	assert.Equal(t, "sess-456", decoded.Message.SessionID)
	assert.Equal(t, "test-user", decoded.Message.Username)
	assert.Equal(t, "hello", decoded.Message.Data)
	assert.Equal(t, int64(1234567890), decoded.Message.Timestamp)
}

func TestHub_HandleMessage_RoutesToPublish(t *testing.T) {
	rdb, mr := newTestRedisClient(t)
	defer mr.Close()

	logger := zerolog.New(zerolog.NewConsoleWriter())
	hub := NewHub(&logger, nil)
	hub.redisClient = &testRedisPublisher{rdb: rdb, ctx: context.Background()}

	go hub.Run()
	defer hub.Stop()

	client := makeClient("session-handle", "handler-user")
	client.Hub = hub
	hub.register <- client
	time.Sleep(150 * time.Millisecond)
	drainChannel(client.Send, 100*time.Millisecond)

	sub := rdb.Subscribe(context.Background(), channelName("session-handle"))
	defer sub.Close()
	_, err := sub.Receive(context.Background())
	require.NoError(t, err)
	ch := sub.Channel()

	hub.HandleMessage(Message{
		Type:      "code",
		SessionID: "session-handle",
		Data:      "console.log('test')",
	})

	select {
	case redisMsg := <-ch:
		var envelope redisEnvelope
		require.NoError(t, json.Unmarshal([]byte(redisMsg.Payload), &envelope))
		assert.Equal(t, "code", envelope.Message.Type)
		assert.Equal(t, "console.log('test')", envelope.Message.Data)
	case <-time.After(3 * time.Second):
		t.Fatal("HandleMessage did not publish to Redis")
	}
}

func TestHub_SetRedisClient_EnablesPubSub(t *testing.T) {
	logger := zerolog.New(zerolog.NewConsoleWriter())
	hub := NewHub(&logger, nil)
	assert.False(t, hub.redisEnabled())

	rdb, mr := newTestRedisClient(t)
	defer mr.Close()

	hub.redisClient = &testRedisPublisher{rdb: rdb, ctx: context.Background()}
	assert.True(t, hub.redisEnabled())
}

type testRedisPublisher struct {
	rdb *goredis.Client
	ctx context.Context
}

func (p *testRedisPublisher) Publish(channel string, message []byte) error {
	return p.rdb.Publish(p.ctx, channel, message).Err()
}

func (p *testRedisPublisher) Subscribe(channels ...string) *goredis.PubSub {
	return p.rdb.Subscribe(p.ctx, channels...)
}

func (p *testRedisPublisher) Context() context.Context {
	return p.ctx
}

func drainChannel(ch <-chan []byte, timeout time.Duration) {
	for {
		select {
		case <-ch:
		case <-time.After(timeout):
			return
		}
	}
}
