package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"sockets_app/internal/fileproto"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8000", "адрес сервера")
	path := flag.String("file", "image.png", "путь к отправляемому файлу")
	timeout := flag.Duration("timeout", 30*time.Second, "таймаут передачи")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	if err := run(ctx, *addr, *path); err != nil {
		log.Fatalf("клиент завершился с ошибкой: %v", err)
	}
}

func run(ctx context.Context, addr, path string) error {
	var dialer net.Dialer

	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("подключение к %s: %w", addr, err)
	}
	defer conn.Close()

	if deadline, ok := ctx.Deadline(); ok {
		conn.SetDeadline(deadline)
	}

	sent, err := fileproto.SendFile(conn, path)
	if err != nil {
		return fmt.Errorf("отправка файла: %w", err)
	}

	if tcpConn, ok := conn.(*net.TCPConn); ok {
		if err := tcpConn.CloseWrite(); err != nil {
			return fmt.Errorf("закрытие записи: %w", err)
		}
	}

	fmt.Fprintf(os.Stdout, "отправлено %d байт\n", sent)

	return nil
}
