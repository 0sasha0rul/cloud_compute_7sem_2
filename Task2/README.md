# 2. Счётчик в Docker

В одном контейнере запустил Caddy, во втором - небольшой http сервер на Go с SQLite. Снаружи доступен только Caddy на порту 8082. Он проксирует запросы на `counter:8080`.

Значение счётчика лежит в файле `/data/counter.db`. Папку `/data` вынес в том `counts`.

## Запуск

```sh
cd Task2
docker-compose up --build --wait
```

## Проверка

На первом запуске счётчик равен нулю. Каждый POST на `/add` прибавляет единицу.

```console
$ curl localhost:8082
0
$ curl -X POST localhost:8082/add
1
$ curl -X POST localhost:8082/add
2
$ curl localhost:8082
2
```

Пересоздал оба контейнера.

```sh
docker-compose up --force-recreate --wait
```

Счётчик сохранился.

```console
$ curl localhost:8082
2
```

## Остановка

```sh
docker-compose down
```
