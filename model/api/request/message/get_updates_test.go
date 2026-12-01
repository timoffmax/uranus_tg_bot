package message

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/timoffmax/vocabulary-bot/config"
	"github.com/timoffmax/vocabulary-bot/model/api/request/payload"
)

const fakeToken = "123:fake-token"

const unreachableAddr = "127.0.0.1:1"

const loopbackNetwork = "tcp"

const anyLoopbackAddr = "127.0.0.1:0"

func TestGetUpdatesReportsErrorWhenApiIsUnreachable(t *testing.T) {
	redirectApi(t, unreachableAddr)

	updates := NewGetUpdates(payload.TgPlGetUpdates{Offset: 7})

	if nil == updates.Err {
		t.Fatal("expected a transport error, got nil")
	}

	if 0 != len(updates.ResponsePayload.Items) {
		t.Fatalf("expected no updates, got %d", len(updates.ResponsePayload.Items))
	}
}

func TestGetUpdatesReportsErrorWhenConnectionIsClosed(t *testing.T) {
	redirectApi(t, startClosingServer(t))

	updates := NewGetUpdates(payload.TgPlGetUpdates{})

	if nil == updates.Err {
		t.Fatal("expected a transport error, got nil")
	}
}

func TestGetUpdatesReportsErrorOnNon200Answer(t *testing.T) {
	redirectApi(t, startApiServer(t, http.StatusBadGateway, `{"ok":false,"description":"Bad Gateway"}`))

	updates := NewGetUpdates(payload.TgPlGetUpdates{})

	if nil == updates.Err {
		t.Fatal("expected an error for a 502 answer, got nil")
	}
}

func TestGetUpdatesReadsUpdatesOn200Answer(t *testing.T) {
	redirectApi(t, startApiServer(t, http.StatusOK, `{"ok":true,"result":[{"update_id":42}]}`))

	updates := NewGetUpdates(payload.TgPlGetUpdates{})

	if nil != updates.Err {
		t.Fatalf("expected no error, got %v", updates.Err)
	}

	if 1 != len(updates.ResponsePayload.Items) {
		t.Fatalf("expected 1 update, got %d", len(updates.ResponsePayload.Items))
	}
}

func TestSendMessageDoesNotPanicWhenApiIsUnreachable(t *testing.T) {
	redirectApi(t, unreachableAddr)

	NewSendMessage(payload.TgPlSendMessage{ChatId: 1})
}

// redirectApi points every outgoing connection at addr, so no request reaches the real API.
func redirectApi(t *testing.T, addr string) {
	original := http.DefaultTransport
	transport := original.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	transport.DialContext = fixedDialer{addr: addr}.DialContext
	http.DefaultTransport = transport
	t.Setenv(config.TgBotTokenEnv, fakeToken)

	t.Cleanup(func() {
		http.DefaultTransport = original
	})
}

// fixedDialer connects to addr whatever address is asked for.
type fixedDialer struct {
	addr string
}

func (d fixedDialer) DialContext(ctx context.Context, network string, _ string) (net.Conn, error) {
	dialer := &net.Dialer{}

	return dialer.DialContext(ctx, network, d.addr)
}

// startClosingServer accepts connections and closes them at once, like a dropped link.
func startClosingServer(t *testing.T) string {
	listener, err := net.Listen(loopbackNetwork, anyLoopbackAddr)

	if nil != err {
		t.Fatal(err)
	}

	go closeEveryConnection(listener)

	t.Cleanup(func() {
		listener.Close()
	})

	return listener.Addr().String()
}

// closeEveryConnection closes each accepted connection until the listener is closed.
func closeEveryConnection(listener net.Listener) {
	conn, acceptErr := listener.Accept()

	for nil == acceptErr {
		conn.Close()
		conn, acceptErr = listener.Accept()
	}
}

// startApiServer answers every request with the given status and body over TLS.
func startApiServer(t *testing.T, status int, body string) string {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return server.Listener.Addr().String()
}
