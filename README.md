Приложение для нахождения вакансий, стажировок и работы.

## Настройка расписания

```sh
go run ./cmd/feedcore schedule set 30m
go run ./cmd/feedcore schedule show
```

Конфиг `feedcore/schedule.json` лежит в папке настроек (Linux — `$XDG_CONFIG_HOME` или `~/.config`, macOS — `~/Library/Application Support`, Windows — `%AppData%`).
