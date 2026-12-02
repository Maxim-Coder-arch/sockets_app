# Асинхронное клиент-серверное приложение на сокетах

Практическая работа №63. Исходное задание написано для Python и `asyncio`, здесь оно реализовано на Go.

Сервер обслуживает несколько клиентов одновременно: на каждое принятое соединение запускается отдельная горутина, поэтому медленный клиент не блокирует остальных.

## Соответствие asyncio и Go

| Python / asyncio | Go |
| --- | --- |
| `asyncio.start_server(handle, host, port)` | `net.Listen` + горутина на каждое соединение (`internal/tcpserver`) |
| `async def handle(reader, writer)` | `func(ctx context.Context, conn net.Conn)` |
| `await reader.read(n)` | `conn.Read` / `io.ReadAll` |
| `await reader.readexactly(4)` | `io.ReadFull(conn, header)` |
| `writer.write(data)` + `await writer.drain()` | `conn.Write` / `io.Copy` |
| `writer.close()` + `await writer.wait_closed()` | `conn.Close()` (defer) |
| `asyncio.open_connection(host, port)` | `net.Dialer.DialContext` |
| `asyncio.run(main())` | `main()` + `signal.NotifyContext` |

## Структура

```
cmd/
  task1/server   текстовый сервер
  task1/client   текстовый клиент
  task2/server   сервер приёма изображения
  task2/client   клиент отправки изображения
internal/
  tcpserver      конкурентный TCP-сервер
  textproto      обработчик текстовых сообщений
  fileproto      протокол передачи файла
```

## Задание 1. Текстовые сообщения

Сервер:

```
go run ./cmd/task1/server
```

Клиент (в двух отдельных терминалах):

```
go run ./cmd/task1/client -message "первый клиент"
go run ./cmd/task1/client -message "второй клиент"
```

Сервер печатает полученный текст, отвечает строкой `Получено N байт: <текст>` и закрывает соединение. `N` — длина сообщения в байтах.

Флаги клиента: `-addr` (по умолчанию `127.0.0.1:8000`), `-message`, `-timeout`.

## Задание 2. Передача изображения

Протокол: `[4 байта длины, big-endian][N байт данных]`.

Сервер:

```
go run ./cmd/task2/server -output received.png
```

Клиент:

```
go run ./cmd/task2/client -file image.png
```

Сервер читает заголовок через `io.ReadFull`, затем принимает данные порциями по 4096 байт и печатает прогресс на каждой итерации. Результат сохраняется в `received.png`.

Флаги сервера: `-addr`, `-output`. Флаги клиента: `-addr`, `-file`, `-timeout`.

## Тесты и проверки

```
go vet ./...
go test ./...
```

Тесты покрывают конкурентную обработку клиентов, текстовый протокол и передачу файла, включая неполные данные и пустой файл.

Ручная проверка: два клиента задания 1 запускались одновременно и получили ответы независимо друг от друга; для задания 2 передавался PNG размером 90 272 байта, контрольные суммы SHA-256 исходного и сохранённого файлов совпали.
