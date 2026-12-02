package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"sockets_app/internal/tcpserver"
	"sockets_app/internal/textproto"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8000", "адрес сервера")
	flag.Parse()

	logger := log.New(os.Stdout, "task1-server: ", log.LstdFlags)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	server := tcpserver.New(*addr, textproto.Handler(logger), logger)

	logger.Printf("сервер ждёт на %s", *addr)

	if err := server.ListenAndServe(ctx); err != nil {
		logger.Fatalf("сервер завершился с ошибкой: %v", err)
	}

	logger.Print("сервер остановлен")
}
