# Skipper

Платформа для консультаций с экспертами · Т‑Практикум от Т‑Банка, 2026

Менти выбирает специалиста по навыкам или публикует задачу и получает отклики. Дальше участники обсуждают условия в чате, договариваются о встрече и подтверждают её завершение.

| Ветка | Что внутри |
| --- | --- |
| [api](https://github.com/Kiproniks/Skipper/tree/api) | [Спецификация OpenAPI](openapi.yaml), [чат](docs/chat-websocket.md), [уведомления](docs/notifications-websocket.md) и [протокол споров](docs/dispute-chat-protocol.md) |
| [frontend](https://github.com/Kiproniks/Skipper/tree/frontend) | Интерфейс менти, ментора и администратора на React и TypeScript |
| [backend](https://github.com/Kiproniks/Skipper/tree/backend) | Сервер на Go, [миграции базы данных](https://github.com/Kiproniks/Skipper/tree/backend/migrations) и [тесты API](https://github.com/Kiproniks/Skipper/tree/backend/test/api%20postman) |

## Моя роль — системный аналитик

Вместе с командой провёл 10 интервью с менторами и менти. Составил карту пользовательских историй, определил приоритеты MVP и организовал работу с задачами в Linear. Подготовил UML-диаграмму прецедентов и первую ER-модель. В OpenAPI добавил 33 операции и доработал ещё 11.

## Как предложение становится консультацией

Ментор отправляет условия встречи в чате. Пока менти их не принял, участники видят предложение. Благодаря разделению этих сущностей в списке консультаций нет встреч, на которые пользователь не соглашался.

[![Принятие предложения в чате](https://raw.githubusercontent.com/Kiproniks/Kiproniks/main/skipper/preview.gif)](https://github.com/Kiproniks/Kiproniks/blob/main/skipper/offer.md)

### Критерии приёмки

При нажатии «Принять» клиент отправляет `POST /consultation-offers/{id}/accept`. Для интерфейса важны и статус HTTP, и причина отказа.

| Условие | Ответ API | Что видит менти |
| --- | --- | --- |
| Предложение активно, ментор доступен | `200` | Встреча появляется в списке консультаций |
| Срок ответа истёк или предложение отклонено | `409 · invalid_state` | Предложение уже нельзя принять |
| Ментор недоступен | `409 · offer_unavailable` | Встреча с этим ментором сейчас невозможна |

## Демонстрации

[Путь менти](https://github.com/Kiproniks/Kiproniks/blob/main/skipper/mentee.md) · [Поиск эксперта](https://github.com/Kiproniks/Kiproniks/blob/main/skipper/request.md) · [Согласование условий](https://github.com/Kiproniks/Kiproniks/blob/main/skipper/offer.md) · [Завершение встречи](https://github.com/Kiproniks/Kiproniks/blob/main/skipper/completion.md) · [Разбор спора](https://github.com/Kiproniks/Kiproniks/blob/main/skipper/dispute.md)

Командный проект. В трёх ветках опубликованы снимки исходных репозиториев без истории изменений. [Профиль Кирилла Прыткова](https://github.com/Kiproniks).
