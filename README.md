# go-session-auth

Учебный портал авторизации на Go: регистрация, вход по паролю, сессия в куке и защита от CSRF. Без фреймворков — только стандартная библиотека и две небольшие зависимости (`bcrypt` и, в планах, SQLite).

> Это учебный проект, чтобы разобраться, как авторизация устроена «под капотом». Для продакшена нужны HTTPS, постоянное хранилище и нормальная модель сессий — см. раздел «Ограничения».

## Что умеет

- `POST /register` — регистрация; username и пароль не короче 8 символов, пароль хранится как bcrypt-хеш
- `POST /login` — проверка пароля, выдача двух кук: `session_token` (HttpOnly) и `csrf_token` (доступна JS)
- `POST /protected` — пример защищённого endpoint: проверяет сессионную куку и заголовок `X-CSRF-Token`
- `POST /logout` — удаляет сессию и очищает куки

## Требования

- Go (версия из `go.mod`)
- curl — для проверки руками (или Postman)

## Запуск

```bash
go run .
```

Сервер поднимется на `http://localhost:8080`.

## Эндпоинты

| Метод | Путь | Что нужно | Ответ |
|---|---|---|---|
| `POST` | `/register` | form: `username`, `password` | `200` или `409`/`406` |
| `POST` | `/login` | form: `username`, `password` | `200` + куки или `401` |
| `POST` | `/protected` | куки + заголовок `X-CSRF-Token` + form: `username` | `200` или `401` |
| `POST` | `/logout` | куки + заголовок `X-CSRF-Token` + form: `username` | `200` или `401` |

## Проверка через curl

```bash
# 1. регистрация
curl -i -d 'username=touchfalls&password=password123' \
  http://localhost:8080/register

# 2. логин — куки сохраняем в файл
curl -i -c cookies.txt \
  -d 'username=touchfalls&password=password123' \
  http://localhost:8080/login

# 3. защищённый запрос: CSRF берём из куки
CSRF=$(awk '$6 == "csrf_token" {print $7}' cookies.txt)
curl -i -b cookies.txt \
  -H "X-CSRF-Token: $CSRF" \
  -d 'username=touchfalls' \
  http://localhost:8080/protected

# 4. логаут
curl -i -b cookies.txt \
  -H "X-CSRF-Token: $CSRF" \
  -d 'username=touchfalls' \
  http://localhost:8080/logout
```

Ожидаемый ответ на шаге 3:

```
CSRF validation successful! Welcome touchfalls
```

## Как это работает

1. **Регистрация.** Пароль хешируется через `bcrypt` и сохраняется. В открытом виде пароль нигде не лежит.
2. **Логин.** Сервер сверяет пароль с хешем, генерирует случайные `session_token` и `csrf_token`, кладёт их в куки и в хранилище.
3. **Защищённый запрос.** `Authorize` проверяет три вещи: пользователь существует, кука `session_token` совпадает с сохранённой, заголовок `X-CSRF-Token` совпадает с CSRF-токеном. Любая ошибка — `401`.
4. **Логаут.** Токены стираются на сервере, куки очищаются.

Сессионная кука помечена `HttpOnly` — её не прочитать из JavaScript, поэтому украсть токен через XSS-скрипт сложнее. CSRF-кука, наоборот, доступна клиенту: фронтенд читает её и отправляет обратно в заголовке.

## Почему не обычная HTML-форма

`X-CSRF-Token` — кастомный заголовок, а обычная `<form>` в браузере не умеет их добавлять. Поэтому защищённые запросы шлют через `fetch`/curl/Postman:

```js
const csrf = document.cookie
  .split('; ')
  .find(c => c.startsWith('csrf_token='))
  ?.slice('csrf_token='.length);

await fetch('/protected', {
  method: 'POST',
  headers: { 'X-CSRF-Token': csrf },
  body: new URLSearchParams({ username: 'touchfalls' }),
  credentials: 'same-origin',
});
```

## Структура проекта

```
main.go     — маршруты и обработчики (/register, /login, /protected, /logout)
session.go  — Authorize: проверка сессии и CSRF
utils.go    — bcrypt-хеширование и генерация токенов
```

## Ограничения (важно)

- **Пользователи и сессии живут в памяти.** Перезапуск сервера — и все аккаунты исчезают. В планах SQLite (`portal.db`), см. «Дальше».
- **Одна сессия на пользователя.** Новый логин затирает токены предыдущего, поэтому вторая вкладка/устройство «разлогинит» первую.
- **Нет HTTPS.** Куки без флага `Secure`, по HTTP. Для локальной разработки нормально, наружу так выпускать нельзя.
- **Нет rate limiting.** Пароль можно перебирать без ограничений.
- **Это учебный код**, а не готовая библиотека аутентификации.

## Дальше

- [ ] Хранить пользователей в SQLite (`modernc.org/sqlite`, файл `portal.db`)
- [ ] Отдельная таблица сессий с ключом по токену — несколько устройств на пользователя
- [ ] `SameSite` и `Secure` для кук, HTTPS
- [ ] Тесты на регистрацию, логин и CSRF
- [ ] Простая HTML/JS-страница вместо ручных curl-запросов

## Лицензия

MIT — добавь файл `LICENSE`, если хочешь зафиксировать.
