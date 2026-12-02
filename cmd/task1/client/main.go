package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8000", "адрес сервера")
	message := flag.String("message", "Привет, сервер!", "сообщение для отправки")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут обмена")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	if err := run(ctx, *addr, *message); err != nil {
		log.Fatalf("клиент завершился с ошибкой: %v", err)
	}
}

func run(ctx context.Context, addr, message string) error {
	var dialer net.Dialer

	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("подключение к %s: %w", addr, err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		conn.SetDeadline(deadline)
	}

	if _, err := io.WriteString(conn, message); err != nil {
		return fmt.Errorf("отправка сообщения: %w", err)
	}

	if tcpConn, ok := conn.(*net.TCPConn); ok {
		if err := tcpConn.CloseWrite(); err != nil {
			return fmt.Errorf("закрытие записи: %w", err)
		}
	}

	response, err := io.ReadAll(conn)
	if err != nil {
		return fmt.Errorf("чтение ответа: %w", err)
	}

	fmt.Fprintln(os.Stdout, string(response))

	return nil
}
