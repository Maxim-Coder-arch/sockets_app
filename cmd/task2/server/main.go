package main

import (
	"context"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"sockets_app/internal/fileproto"
	"sockets_app/internal/tcpserver"
)

const readTimeout = time.Minute

type logWriter struct {
	logger *log.Logger
}

func (w logWriter) Write(p []byte) (int, error) {
	w.logger.Print(strings.TrimRight(string(p), "\n"))

	return len(p), nil
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8000", "адрес сервера")
	output := flag.String("output", "received.png", "путь для сохранения файла")
	flag.Parse()

	logger := log.New(os.Stdout, "task2-server: ", log.LstdFlags)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := tcpserver.New(*addr, handler(logger, *output), logger)

	logger.Printf("сервер ждёт на %s", *addr)

	if err := server.ListenAndServe(ctx); err != nil {
		logger.Fatalf("сервер завершился с ошибкой: %v", err)
	}

	logger.Print("сервер остановлен")
}

func handler(logger *log.Logger, output string) tcpserver.Handler {
	return func(ctx context.Context, conn net.Conn) {
		if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			logger.Printf("ошибка настройки соединения %s: %v", conn.RemoteAddr(), err)
			return
		}

		received, err := fileproto.ReceiveFile(conn, output, logWriter{logger: logger})
		if err != nil {
			logger.Printf("ошибка приёма от %s: %v", conn.RemoteAddr(), err)
			return
		}

		logger.Printf("файл сохранён в %s, размер %d байт", output, received)
	}
}
