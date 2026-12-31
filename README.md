# Skipper

Платформа для консультаций с экспертами · Т‑Практикум от Т‑Банка, 2026

Менти выбирает специалиста по навыкам или публикует задачу и получает отклики. Дальше участники обсуждают условия в чате, договариваются о встрече и подтверждают её завершение.

| Ветка | Что внутри |
| --- | --- |
| [api](https://github.com/Kiproniks/Skipper/tree/api) | [Спецификация OpenAPI](openapi.yaml), [чат](docs/chat-websocket.md), [уведомления](docs/notifications-websocket.md) и [протокол споров](docs/dispute-chat-protocol.md) |
| [frontend](https://github.com/Kiproniks/Skipper/tree/frontend) | Интерфейс менти, ментора и администратора на React и TypeScript |
| [backend](https://github.com/Kiproniks/Skipper/tree/backend) | Сервер на Go, [миграции базы данных](https://github.com/Kiproniks/Skipper/tree/backend/migrations) и [тесты API](https://github.com/Kiproniks/Skipper/tree/backend/test/api%20postman) |

## Моя роль – системный аналитик

- Сформулировал гипотезы о проблемах менторов и менти. Проводил интервью и анализировал ответы. По итогам **10 интервью** подтвердились **7 гипотез**.
- Составил карту пользовательских историй и определил приоритеты для MVP.
- Вёл доску задач в Linear, фиксировал требования и зависимости между задачами.
- Смоделировал сценарии взаимодействия пользователей с системой в UML и подготовил ER-диаграмму базы данных.
- Спроектировал REST API для заявок, чатов, консультаций, статей и споров. В OpenAPI описал **33 новые операции** и доработал **ещё 11**.
- Описал события WebSocket для обмена сообщениями и доставки уведомлений.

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
