package tcpserver

import (
	"context"
	"io"
	"log"
	"net"
	"sync"
	"testing"
	"time"
)

func TestServeHandlesClientsConcurrently(t *testing.T) {
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})

	var once sync.Once

	handler := func(ctx context.Context, conn net.Conn) {
		buffer := make([]byte, 1)

		if _, err := io.ReadFull(conn, buffer); err != nil {
			return
		}

		if buffer[0] == '1' {
			once.Do(func() { close(firstStarted) })
			<-releaseFirst
			conn.Write([]byte("первый"))

			return
		}

		conn.Write([]byte("второй"))
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("не удалось открыть слушатель: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	server := New("", handler, log.New(io.Discard, "", 0))
	done := make(chan error, 1)

	go func() {
		done <- server.Serve(ctx, listener)
	}()

	first, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("не удалось подключить первого клиента: %v", err)
	}
	defer first.Close()

	if _, err := first.Write([]byte("1")); err != nil {
		t.Fatalf("не удалось отправить данные первого клиента: %v", err)
	}

	select {
	case <-firstStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("сервер не начал обработку первого клиента")
	}

	second, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatalf("не удалось подключить второго клиента: %v", err)
	}
	defer second.Close()

	if _, err := second.Write([]byte("2")); err != nil {
		t.Fatalf("не удалось отправить данные второго клиента: %v", err)
	}

	second.SetReadDeadline(time.Now().Add(2 * time.Second))

	response, err := io.ReadAll(second)
	if err != nil {
		t.Fatalf("второй клиент не получил ответ, пока первый занят: %v", err)
	}

	if string(response) != "второй" {
		t.Fatalf("неожиданный ответ второму клиенту: %q", response)
	}

	close(releaseFirst)

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("сервер завершился с ошибкой: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("сервер не завершился после отмены контекста")
	}
}
