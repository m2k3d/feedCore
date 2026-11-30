Приложение для нахождения вакансий, стажировок и работы.

## Настройка расписания

```sh
go run ./cmd/feedcore schedule set 30m
go run ./cmd/feedcore schedule show
```

Конфиг `feedcore/schedule.json` лежит в папке настроек (Linux — `$XDG_CONFIG_HOME` или `~/.config`, macOS — `~/Library/Application Support`, Windows — `%AppData%`).

## База источников

Запусти свой PostgreSQL и укажи строку подключения к существующей базе в переменной `DATABASE_URL`. Роли нужны права на создание таблиц в целевой схеме.

Например, для локального PostgreSQL на Linux или macOS:

```sh
export DATABASE_URL='postgresql://feedcore:password@localhost:5432/feedcore?sslmode=disable'
go run ./cmd/feedcore db check
```

В Windows PowerShell задай ту же строку через `$env:DATABASE_URL = '...'`.

Команды `run` и `db check` подключаются к базе и применяют новые миграции. Сеансы feedCore используют UTC.
