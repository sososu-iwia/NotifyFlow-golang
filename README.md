# AP2 Assignment 3 — Event-Driven Architecture with RabbitMQ

## Архитектура

```
┌──────────┐  POST /orders   ┌───────────────┐   gRPC ProcessPayment   ┌──────────────────┐
│  Client  │────────────────►│ Order Service │────────────────────────►│ Payment Service  │
└──────────┘                 │  HTTP :8080   │                          │  gRPC :50051     │
                             └───────────────┘                          │  HTTP :8081      │
                                                                        └────────┬─────────┘
                                                                                 │
                                                              AMQP publish       │ (после коммита в БД)
                                                                                 │
                                                                        ┌────────▼─────────┐
                                                                        │    RabbitMQ      │
                                                                        │  payment.        │
                                                                        │  completed       │
                                                                        │  (durable)       │
                                                                        └────────┬─────────┘
                                                                                 │
                                                              AMQP consume       │ manual ACK
                                                                                 │
                                                                        ┌────────▼─────────┐
                                                                        │  Notification    │
                                                                        │  Service         │
                                                                        │  (Consumer)      │
                                                                        └──────────────────┘
```

## Структура проекта

```
assignment3/
├── docker-compose.yml
├── README.md
├── order-service/
│   ├── cmd/order-service/main.go          # entry point, manual DI
│   ├── internal/
│   │   ├── domain/order.go                # Order entity
│   │   ├── usecase/interfaces.go          # порты (интерфейсы)
│   │   ├── usecase/order.go               # бизнес-логика
│   │   ├── repository/order.go            # postgres
│   │   ├── repository/mock.go             # in-memory для тестов
│   │   ├── transport/http/order_handler.go
│   │   ├── transport/http/payment_client.go  # gRPC клиент
│   │   ├── transport/http/interfaces.go
│   │   └── transport/grpc/order_stream_server.go
│   ├── migrations/001_create_orders.sql
│   └── Dockerfile
├── payment-service/
│   ├── cmd/payment-service/main.go        # entry point, manual DI
│   ├── internal/
│   │   ├── domain/payment.go              # Payment entity
│   │   ├── usecase/interfaces.go          # порты (интерфейсы)
│   │   ├── usecase/payment.go             # бизнес-логика
│   │   ├── repository/payment.go          # postgres
│   │   ├── repository/mock.go             # in-memory для тестов
│   │   ├── messaging/publisher.go         # интерфейс EventPublisher
│   │   ├── messaging/rabbitmq_publisher.go # реализация RabbitMQ
│   │   ├── transport/grpc/payment_grpc_server.go
│   │   ├── transport/http/payment_handler.go
│   │   └── transport/http/interfaces.go
│   ├── migrations/001_create_payments.sql
│   └── Dockerfile
└── notification-service/
    ├── cmd/notification-service/main.go   # entry point
    ├── internal/
    │   ├── domain/event.go                # PaymentEvent
    │   ├── usecase/notification.go        # идемпотентность + бизнес-логика
    │   └── messaging/consumer.go          # RabbitMQ consumer, manual ACK
    └── Dockerfile
```

## Как запустить

```bash
docker compose up --build
```

Подождать ~30 секунд пока все сервисы поднимутся.

## Тестирование

### Создать заказ (запускает весь EDA флоу)

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "cust-123",
    "item_name":   "iPhone 15",
    "amount":      99999
  }'
```

Ответ:
```json
{
  "ID": "uuid",
  "CustomerID": "cust-123",
  "ItemName": "iPhone 15",
  "Amount": 99999,
  "Status": "Paid",
  "CreatedAt": "..."
}
```

### Смотреть уведомления (notification-service)

```bash
docker compose logs -f notification-service
```

Вывод:
```
[Notification] Sent email to unknown@example.com for Order #<uuid>. Amount: $999.99 Status: Authorized
```

### Получить заказ

```bash
curl http://localhost:8080/orders/<id>
```

### Отменить заказ (только Pending)

```bash
curl -X PATCH http://localhost:8080/orders/<id>/cancel
```

### Статистика по клиенту

```bash
curl "http://localhost:8080/orders/revenue?customer_id=cust-123"
```

### Получить информацию о платеже

```bash
curl http://localhost:8081/payments/<order_id>
```

### RabbitMQ Management UI

Открыть **http://localhost:15672** (логин: `guest` / `guest`)

Там можно увидеть очередь `payment.completed` и вручную публиковать тестовые сообщения.

### Остановить

```bash
docker compose down       # остановить контейнеры
docker compose down -v    # остановить + удалить данные
```

---

## Стратегия идемпотентности

**Проблема:** RabbitMQ гарантирует доставку *at-least-once*. Если consumer упадёт
до ACK — брокер повторно доставит то же сообщение.

**Решение:** Каждое `PaymentEvent` содержит уникальный `event_id` (UUID),
сгенерированный Payment Service перед публикацией. Notification Service хранит
все обработанные `event_id` в in-memory map с `sync.Mutex`.

Алгоритм:
1. Сообщение приходит → десериализуем JSON
2. Проверяем `event_id` в `processedIDs`
3. **Найден** → дубликат → `Ack` (убираем из очереди) и выходим
4. **Не найден** → выполняем бизнес-логику (логируем email)
5. Добавляем `event_id` в `processedIDs`
6. `Ack` — сообщение удаляется из очереди

---

## ACK логика

Consumer использует **ручные подтверждения** (`autoAck = false`):

| Ситуация | Действие | Результат |
|---|---|---|
| Уведомление отправлено успешно | `msg.Ack(false)` | Сообщение удалено из очереди |
| Дубликат `event_id` | `msg.Ack(false)` | Дубликат удалён, обработка пропущена |
| Битое JSON сообщение | `msg.Nack(false, false)` | Сообщение выброшено (retry не поможет) |

Сообщение **никогда** не ACK-ается до того, как строка лога напечатана.
Если процесс упадёт — брокер повторно доставит сообщение.

---

## Надёжность доставки

- Очередь объявлена с `durable: true` — переживёт рестарт брокера
- Сообщения публикуются с `DeliveryMode: Persistent` — переживут рестарт брокера
- Publisher и Consumer объявляют одинаковые параметры очереди

---

## Graceful Shutdown

| Сервис | Поведение |
|---|---|
| Payment Service | `SIGTERM/SIGINT` → завершает текущие gRPC запросы → `defer rabbitPublisher.Close()` |
| Notification Service | `SIGTERM/SIGINT` → `consumer.Close()` → неACK-нутые сообщения автоматически возвращаются в очередь |

---

## Статусы

### Заказы

| Статус | Описание |
|---|---|
| Pending | Создан, ожидает оплаты |
| Paid | Оплата прошла успешно |
| Failed | Оплата отклонена или сервис недоступен |
| Cancelled | Отменён до оплаты |

### Платежи

| Статус | Описание |
|---|---|
| Authorized | Оплата успешна (amount ≤ 100 000 центов) |
| Declined | Отклонён (amount > 100 000 центов = $1000) |
