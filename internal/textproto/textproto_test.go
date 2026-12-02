package textproto

import (
	"context"
	"io"
	"log"
	"net"
	"strings"
	"testing"
)

func startServer(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("не удалось открыть слушатель: %v", err)
	}

	logger := log.New(io.Discard, "", 0)

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}

			go func() {
				defer conn.Close()
				Handle(context.Background(), conn, logger)
			}()
		}
	}()

	return listener
}

func TestHandleRespondsWithByteCount(t *testing.T) {
	listener := startServer(t)
	defer listener.Close()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("не удалось подключиться: %v", err)
	}
	defer conn.Close()

	message := "привет, сервер"

	if _, err := io.WriteString(conn, message); err != nil {
		t.Fatalf("не удалось отправить сообщение: %v", err)
	}

	if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
		t.Fatalf("не удалось закрыть запись: %v", err)
	}

	response, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("не удалось прочитать ответ: %v", err)
	}

	expected := "Получено 26 байт: привет, сервер"

	if string(response) != expected {
		t.Fatalf("ответ %q не совпадает с ожидаемым %q", response, expected)
	}
}

func TestHandleAcceptsEmptyMessage(t *testing.T) {
	listener := startServer(t)
	defer listener.Close()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("не удалось подключиться: %v", err)
	}
	defer conn.Close()

	if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
		t.Fatalf("не удалось закрыть запись: %v", err)
	}

	response, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("не удалось прочитать ответ: %v", err)
	}

	if !strings.HasPrefix(string(response), "Получено 0 байт:") {
		t.Fatalf("неожиданный ответ на пустое сообщение: %q", response)
	}
}
