package textproto

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

const (
	MaxMessageSize = 64 << 10

	readTimeout = 5 * time.Second
)

func Handler(logger *log.Logger) func(context.Context, net.Conn) {
	return func(ctx context.Context, conn net.Conn) {
		if err := Handle(ctx, conn, logger); err != nil && logger != nil {
			logger.Printf("ошибка обработки %s: %v", conn.RemoteAddr(), err)
		}
	}
}

func Handle(ctx context.Context, conn net.Conn, logger *log.Logger) error {
	if err := conn.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
		return err
	}

	data, err := io.ReadAll(io.LimitReader(conn, MaxMessageSize+1))
	if err != nil {
		return fmt.Errorf("чтение сообщения: %w", err)
	}

	if len(data) > MaxMessageSize {
		return fmt.Errorf("сообщение превышает %d байт", MaxMessageSize)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	if logger != nil {
		logger.Printf("получено от %s: %s", conn.RemoteAddr(), data)
	}

	response := fmt.Sprintf("Получено %d байт: %s", len(data), data)

	if _, err := io.WriteString(conn, response); err != nil {
		return fmt.Errorf("отправка ответа: %w", err)
	}

	return nil
}
