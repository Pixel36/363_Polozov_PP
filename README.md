# Библиотека - API для учёта книг

Простое API для работы с книгами, пользователями и выдачей.

## Запуск

```powershell
go mod tidy
go run main.go
```

Сервер: `http://localhost:8080`

## Эндпоинты

| Метод | URL | Описание |
|-------|-----|----------|
| POST | `/books` | добавить книгу |
| GET | `/books` | список книг (пагинация, фильтр) |
| GET | `/books/{id}` | книга по ID |
| PUT | `/books/{id}` | обновить книгу |
| POST | `/users` | зарегистрировать пользователя |
| GET | `/users/{id}/books` | книги на руках у пользователя |
| POST | `/issues` | выдать книгу |
| POST | `/returns` | вернуть книгу |

## Примеры запросов

### Добавить книгу
```powershell
$body = @{
    title = "Война и мир"
    author = "Лев Толстой"
    isbn = "978-5-17-118919-8"
    year = 1869
} | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/books" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
```

### Список всех книг
```bash
curl.exe http://localhost:8080/books
```

### Пагинация (страницы книг)
```bash
curl.exe "http://localhost:8080/books?limit=5&offset=5"
```

### Фильтр по автору
```bash
curl.exe "http://localhost:8080/books?author=Лев%20Толстой"
```

### Фильтр по статусу
```bash
curl.exe "http://localhost:8080/books?status=Available"
```

### Получить книгу по ID
```bash
curl.exe http://localhost:8080/books/df7e74fb-7d80-4616-9cc8-69cab67249ee
```

### Обновить книгу
```powershell
$body = @{ title = "Война и мир. Том 1" } | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/books/df7e74fb-7d80-4616-9cc8-69cab67249ee" -Method Put -Body $bytes -ContentType "application/json; charset=utf-8"
```

### Зарегистрировать пользователя
```powershell
$body = @{
    name = "Иван Петров"
    email = "ivan@example.com"
} | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/users" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
```

### Список книг пользователя
```bash
curl.exe http://localhost:8080/users/f3cd7505-28ae-47a3-b2ad-c657f48942ec/books
```

### Выдать книгу
```powershell
$body = @{
    book_id = "df7e74fb-7d80-4616-9cc8-69cab67249ee"
    user_id = "f3cd7505-28ae-47a3-b2ad-c657f48942ec"
} | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/issues" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
```

### Вернуть книгу
```powershell
$body = @{
    book_id = "df7e74fb-7d80-4616-9cc8-69cab67249ee"
    user_id = "f3cd7505-28ae-47a3-b2ad-c657f48942ec"
} | ConvertTo-Json
$bytes = [System.Text.Encoding]::UTF8.GetBytes($body)
Invoke-RestMethod -Uri "http://localhost:8080/returns" -Method Post -Body $bytes -ContentType "application/json; charset=utf-8"
```

## Особенности реализации

- Для **чтения** используйте `curl.exe` - он корректно показывает русские буквы (у PowerShell с этим проблемы).
- Для **записи** используйте `Invoke-RestMethod` с ручной кодировкой UTF‑8 - данные сохраняются в БД нормально.
- Если в ответе `Invoke-RestMethod` кракозябры - это особенности вывода PowerShell, не обращайте внимания, данные правильные. Проверяйте через `curl.exe`.
