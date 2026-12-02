package fileproto

import (
	"bytes"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestSendReceiveRoundTrip(t *testing.T) {
	payload := make([]byte, 100_000)

	if _, err := rand.Read(payload); err != nil {
		t.Fatalf("не удалось подготовить данные: %v", err)
	}

	client, server := net.Pipe()

	sendErr := make(chan error, 1)

	go func() {
		_, err := Send(client, bytes.NewReader(payload), int64(len(payload)))
		client.Close()
		sendErr <- err
	}()

	path := filepath.Join(t.TempDir(), "received.bin")

	var progress bytes.Buffer

	received, err := ReceiveFile(server, path, &progress)
	if err != nil {
		t.Fatalf("не удалось принять файл: %v", err)
	}

	if err := <-sendErr; err != nil {
		t.Fatalf("не удалось отправить файл: %v", err)
	}

	if received != int64(len(payload)) {
		t.Fatalf("получено %d байт вместо %d", received, len(payload))
	}

	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("не удалось прочитать сохранённый файл: %v", err)
	}

	if !bytes.Equal(actual, payload) {
		t.Fatal("содержимое сохранённого файла не совпадает с исходным")
	}

	if progress.Len() == 0 {
		t.Fatal("прогресс приёма не был записан")
	}
}

func TestReceiveEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.bin")

	received, err := ReceiveFile(bytes.NewReader([]byte{0, 0, 0, 0}), path, nil)
	if err != nil {
		t.Fatalf("не удалось принять пустой файл: %v", err)
	}

	if received != 0 {
		t.Fatalf("получено %d байт вместо 0", received)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("не удалось получить информацию о файле: %v", err)
	}

	if info.Size() != 0 {
		t.Fatalf("размер сохранённого файла %d вместо 0", info.Size())
	}
}

func TestReceiveRejectsTruncatedData(t *testing.T) {
	data := []byte{0, 0, 0, 10, 1, 2, 3}

	path := filepath.Join(t.TempDir(), "truncated.bin")

	received, err := ReceiveFile(bytes.NewReader(data), path, nil)
	if err == nil {
		t.Fatal("ожидалась ошибка при неполных данных")
	}

	if received != 3 {
		t.Fatalf("получено %d байт вместо 3", received)
	}
}

func TestReceiveRejectsTruncatedHeader(t *testing.T) {
	path := filepath.Join(t.TempDir(), "header.bin")

	if _, err := ReceiveFile(bytes.NewReader([]byte{0, 0}), path, nil); err == nil {
		t.Fatal("ожидалась ошибка при неполном заголовке")
	}
}

func TestSendRejectsShortReader(t *testing.T) {
	var buffer bytes.Buffer

	if _, err := Send(&buffer, bytes.NewReader([]byte{1, 2, 3}), 10); err == nil {
		t.Fatal("ожидалась ошибка при недостатке данных")
	}
}

func TestReceiveRejectsOversizedFile(t *testing.T) {
	data := []byte{0xFF, 0xFF, 0xFF, 0xFF}

	path := filepath.Join(t.TempDir(), "huge.bin")

	if _, err := ReceiveFile(bytes.NewReader(data), path, nil); err == nil {
		t.Fatal("ожидалась ошибка при слишком большом размере файла")
	}
}
