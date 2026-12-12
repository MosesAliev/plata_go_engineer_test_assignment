# plata_go_engineer_test_assignment
Сервис котировок валютных курсов.

## Получение котировок из exchangeratesapi.io

Задайте ключ [Exchange Rates API](https://exchangeratesapi.io/) в окружении процесса:

```sh
export EXCHANGERATES_API_KEY='<ваш API-ключ>'
```

Для обновления вызовите `usecase.Update(ctx, "USD/MXN")`. `QuoteUpdateService.Update(ctx, q)` запрашивает курс по `q.Code()` и передаёт заполненный `q` в репозиторий. При пустом ключе или ошибке API метод возвращает ошибку до обращения к репозиторию.

`q.Price()` — количество MXN за 1 USD, `q.UpdatedAt()` — время котировки от поставщика (UTC). Клиент использует `GET /v1/latest` с базовой валютой EUR: для `EUR/MXN` берёт курс MXN напрямую, а для `USD/MXN` делит курс MXN на курс USD из того же ответа.

Тесты клиента используют локальный HTTP-сервер и не требуют действующего ключа: `go test ./internal/exchangerates`.
