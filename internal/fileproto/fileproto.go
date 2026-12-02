package fileproto

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

const (
	HeaderSize = 4

	MaxFileSize = 1 << 30

	chunkSize = 4096
)

func SendFile(w io.Writer, path string) (int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return 0, err
	}

	if info.Size() > MaxFileSize {
		return 0, fmt.Errorf("файл слишком большой: %d байт", info.Size())
	}

	return Send(w, file, info.Size())
}

func Send(w io.Writer, r io.Reader, size int64) (int64, error) {
	if size < 0 || size > MaxFileSize {
		return 0, fmt.Errorf("недопустимый размер файла: %d", size)
	}

	var header [HeaderSize]byte

	binary.BigEndian.PutUint32(header[:], uint32(size))

	if _, err := w.Write(header[:]); err != nil {
		return 0, fmt.Errorf("запись длины файла: %w", err)
	}

	written, err := io.Copy(w, io.LimitReader(r, size))
	if err != nil {
		return written, fmt.Errorf("отправка данных: %w", err)
	}

	if written != size {
		return written, fmt.Errorf("отправлено %d из %d байт", written, size)
	}

	return written, nil
}

func ReceiveFile(r io.Reader, path string, progress io.Writer) (int64, error) {
	file, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	received, err := Receive(r, file, progress)
	if err != nil {
		return received, err
	}

	if err := file.Sync(); err != nil {
		return received, err
	}

	return received, nil
}

func Receive(r io.Reader, w io.Writer, progress io.Writer) (int64, error) {
	var header [HeaderSize]byte

	if _, err := io.ReadFull(r, header[:]); err != nil {
		return 0, fmt.Errorf("чтение длины файла: %w", err)
	}

	size := int64(binary.BigEndian.Uint32(header[:]))

	if size > MaxFileSize {
		return 0, fmt.Errorf("заявленный размер слишком велик: %d байт", size)
	}

	buffer := make([]byte, chunkSize)

	var received int64

	for received < size {
		chunk := buffer

		if remaining := size - received; remaining < int64(len(chunk)) {
			chunk = chunk[:remaining]
		}

		n, err := r.Read(chunk)

		if n > 0 {
			if _, writeErr := w.Write(chunk[:n]); writeErr != nil {
				return received, fmt.Errorf("запись данных: %w", writeErr)
			}

			received += int64(n)

			if progress != nil {
				fmt.Fprintf(progress, "получено %d из %d байт\n", received, size)
			}
		}

		if err != nil {
			if err == io.EOF {
				return received, fmt.Errorf("соединение закрыто: получено %d из %d байт", received, size)
			}

			return received, fmt.Errorf("чтение данных: %w", err)
		}
	}

	return received, nil
}
