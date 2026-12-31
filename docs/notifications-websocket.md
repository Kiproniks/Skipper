# Личные уведомления по жалобам

Контракт дополняет [OpenAPI](../openapi.yaml) и [протокол WebSocket](chat-websocket.md). История читается через REST, события приходят через существующее соединение `GET /ws`. Прочтение и удаление доступны через WebSocket и REST. Владельца сервер определяет по авторизации запроса или соединения.

## Только итог рассмотрения

Уведомления создаются только при фактическом переходе жалобы в `closed`. Подача жалобы и назначение администратора в `in_review` уведомлений не создают.

| Получатель | Тип уведомления | Данные результата |
| --- | --- | --- |
| Заявитель | `report_result` | ID собственной жалобы для чтения ответа |
| Владелец профиля, автор статьи или автор отзыва | `content_report_result` | Объект, принятое действие и сообщение о результате |

Результат получают обе стороны при любом решении, включая `dismiss`. Для жалобы на отзыв владельцем считается пользователь, написавший отзыв, а не ментор, о котором он написан. Получатель определяется по объекту, независимо от его текущей роли.

Уведомление владельцу не содержит ID жалобы, личности заявителя, исходной причины или личного комментария заявителю. Оно не даёт доступ к чужому `GET /reports/{id}`. Сообщение владельцу формируется по результату. Если заявитель и владелец совпадают, создаётся одно `report_result`.

При `delete_review` результат автору содержит `consultation_id`, `reason=platform_rules_violation`, `can_review_again=true` и сообщение: «Ваш отзыв удалён за нарушение правил платформы. Вы можете оставить новый отзыв по этой же консультации с соблюдением правил платформы». Обычные проверки участия и завершения консультации сохраняются. Новый отзыв получает новый ID, старые жалобы и споры остаются связаны с удалённым.

Закрытие жалобы, эффект решения и уведомления каждому уникальному получателю сохраняются одной транзакцией. События отправляются после коммита во все активные соединения каждого получателя. Отсутствие соединения не отменяет запись в БД. Точный повтор закрытия не создаёт дубликатов. Закрытие другой жалобы создаёт результат по этой другой жалобе без повторного удаления уже удалённого отзыва.

## История через REST

`GET /notifications` возвращает все неудалённые уведомления пользователя без пагинации, по `created_at DESC, id DESC`:

```json
{
  "items": [
    {
      "id": 102,
      "type": "report_result",
      "report_id": 51,
      "target_type": "review",
      "status": "closed",
      "is_read": false,
      "created_at": "2026-12-14T10:30:00Z"
    }
  ],
  "unread_count": 1
}
```

Необязательный фильтр `is_read=true` или `is_read=false` ограничивает `items`. `unread_count` всегда показывает все непрочитанные неудалённые уведомления владельца независимо от фильтра. Просмотр истории не меняет прочтение.

Уведомление различается полем `type`: `report_result` или `content_report_result`. Поле `status` всегда равно `closed`: уведомлений о `new` и `in_review` нет. Собственный ответ заявитель читает через `GET /reports/{id}`. Результат владельцу содержит `target_type`, `target_id`, `action` и `message`, без идентификатора чужой жалобы. Оба типа поддерживают `profile`, `review` и `article`. Дополнительные поля удаления отзыва передаются только при `delete_review`, а `fields` со списком сброшенных полей — только при `reset_profile_fields`.

## Резервные REST-операции

Если WebSocket недоступен, клиент выполняет те же действия через REST с access-токеном.

| Метод | Тело запроса | Ответ `200 OK` |
| --- | --- | --- |
| `PATCH /notifications/{id}` | `{"is_read": true}` или `{"is_read": false}` | `notification` и `unread_count` |
| `DELETE /notifications/{id}` | Без тела | `notification_id` и `unread_count` |

REST и WebSocket меняют одно состояние и используют один счётчик. После фактического изменения открытые вкладки владельца получают `notification.updated` или `notification.deleted` и при REST-запросе. Повторный PATCH с тем же значением не создаёт события. Чужое, отсутствующее или уже удалённое уведомление возвращает `404 notification_not_found`.

Если подтверждение команды удаления потерялось и резервный DELETE вернул `404`, клиент может перечитать `GET /notifications` и синхронизировать список и счётчик.

## Команды клиента

Используются существующие `event`, `request_id`, `data` и подтверждения `command.succeeded`/`command.failed`. Ответ получает только отправившее соединение. В данных уведомлений нет `chat_id`.

### Изменить прочтение

Схема OpenAPI: `NotificationReadCommand`.

```json
{
  "event": "notification.read",
  "request_id": "de305d54-75b4-431b-adb2-eb6b9e546014",
  "data": {
    "notification_id": 102,
    "is_read": true
  }
}
```

`is_read` обязателен: `true` отмечает прочитанным, `false` возвращает в непрочитанные. Сервер проверяет принадлежность уведомления пользователю и сохраняет состояние. Повтор того же значения не меняет счётчик и не создаёт повторное событие.

Успешный ответ содержит `data` по схеме `NotificationReadResult`:

```json
{
  "event": "command.succeeded",
  "request_id": "de305d54-75b4-431b-adb2-eb6b9e546014",
  "data": {
    "notification": {
      "id": 102,
      "type": "report_result",
      "report_id": 51,
      "target_type": "review",
      "status": "closed",
      "is_read": true,
      "created_at": "2026-12-14T10:30:00Z"
    },
    "unread_count": 0
  }
}
```

После фактического изменения всем соединениям владельца, включая отправившее, приходит `notification.updated` с теми же данными `notification` и `unread_count`.

### Удалить уведомление

Схема OpenAPI: `NotificationDeleteCommand`.

```json
{
  "event": "notification.delete",
  "request_id": "59a3de83-1d4e-4ed4-aae8-1f51b23b8da6",
  "data": {
    "notification_id": 102
  }
}
```

Удаление уведомления не удаляет жалобу и ответ. Удалённое уведомление не входит в историю и счётчик. Ответ содержит `data` по схеме `NotificationDeleteResult`:

```json
{
  "event": "command.succeeded",
  "request_id": "59a3de83-1d4e-4ed4-aae8-1f51b23b8da6",
  "data": {
    "notification_id": 102,
    "unread_count": 0
  }
}
```

После коммита всем соединениям владельца приходит `notification.deleted` с теми же `notification_id` и `unread_count`. Повтор удаления отсутствующего уведомления возвращает `notification_not_found`, как и обращение к чужому уведомлению. Если подтверждение было потеряно, клиент может перечитать GET и убедиться, что уведомления больше нет.

## События сервера

| Событие | Данные | Схема OpenAPI |
| --- | --- | --- |
| `notification.created` | `notification`, `unread_count` | `NotificationCreatedEvent` |
| `notification.updated` | `notification`, `unread_count` | `NotificationUpdatedEvent` |
| `notification.deleted` | `notification_id`, `unread_count` | `NotificationDeletedEvent` |

Пример нового уведомления:

```json
{
  "event": "notification.created",
  "data": {
    "notification": {
      "id": 102,
      "type": "report_result",
      "report_id": 51,
      "target_type": "review",
      "status": "closed",
      "is_read": false,
      "created_at": "2026-12-14T10:30:00Z"
    },
    "unread_count": 1
  }
}
```

Пример результата рассмотрения владельцу статьи (схема `ContentReportResultNotification`):

```json
{
  "event": "notification.created",
  "data": {
    "notification": {
      "id": 103,
      "type": "content_report_result",
      "target_type": "article",
      "target_id": 77,
      "is_read": false,
      "created_at": "2026-12-14T10:31:00Z",
      "status": "closed",
      "action": "dismiss",
      "message": "Жалоба на вашу статью рассмотрена и отклонена. Изменения не применены."
    },
    "unread_count": 1
  }
}
```

Пример результата автору удалённого отзыва (схема `ContentReportResultNotification`):

```json
{
  "event": "notification.created",
  "data": {
    "notification": {
      "id": 104,
      "type": "content_report_result",
      "consultation_id": 701,
      "reason": "platform_rules_violation",
      "message": "Ваш отзыв удалён за нарушение правил платформы. Вы можете оставить новый отзыв по этой же консультации с соблюдением правил платформы.",
      "can_review_again": true,
      "is_read": false,
      "created_at": "2026-12-14T10:33:00Z",
      "target_type": "review",
      "target_id": 43,
      "status": "closed",
      "action": "delete_review"
    },
    "unread_count": 1
  }
}
```

События не содержат `request_id` и отправляются только владельцу. Сам факт доставки не меняет `is_read`. Подтверждение команды и событие могут приходить в разном порядке.

## Ошибки и восстановление

Для ошибки команды используется существующий `command.failed` с `request_id` и `error`:

```json
{
  "event": "command.failed",
  "request_id": "59a3de83-1d4e-4ed4-aae8-1f51b23b8da6",
  "error": {
    "code": "notification_not_found",
    "message": "Notification not found."
  }
}
```

Некорректные поля дают `validation_error`, отсутствующее, удалённое или чужое уведомление — `notification_not_found`. Общие правила авторизации, неизвестных команд и ограничения частоты сохраняются из протокола WebSocket.

После подключения или переподключения клиент перечитывает `GET /notifications`. Пропущенные события отдельно не воспроизводятся: восстанавливается сохранённое состояние. Список и события объединяются по ID уведомления. Если событие пришло во время загрузки истории, после завершения запроса история перечитывается ещё раз. При конкурирующих изменениях в нескольких вкладках GET возвращает актуальные список и счётчик.
