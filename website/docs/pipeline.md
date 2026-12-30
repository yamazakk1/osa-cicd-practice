# CI/CD

Основной workflow — `.github/workflows/ci.yml`.

| Job | Назначение |
| --- | --- |
| `changes` | Определяет изменения Go-файлов, зависимостей и настроек CI |
| `test` | Выполняет unit-тесты при push во все ветки, кроме main |
| `lint` | Проверяет код через golangci-lint |
| `sast` | Ищет проблемы безопасности через gosec |
| `secrets` | Проверяет историю Git через gitleaks |
| `build` | После успешных проверок собирает бинарник и сохраняет артефакт |
| `deploy` | Вызывает шаблон `.github/workflows/deploy.yml` |

JSON-отчёты gosec, gitleaks и тестов доступны в Artifacts соответствующего запуска.
Проблемы безопасности блокируют сборку.

## Правила

- Сборка зависит от изменений `**/*.go`, `go.mod`, `go.sum`, `.golangci.yml`
  и `.github/workflows/**`.
- Деплой выполняется при push в main (dev/test/prod) и release/* (dev/test).
- Переменная репозитория `DISABLE_DEPLOY=true` отключает деплой.
- Плановый запуск: понедельник, 03:00 UTC, то есть 06:00 по Москве.
- Ручной и плановый запуски собирают приложение независимо от фильтра файлов,
  но не запускают деплой.

Деплой сейчас является заглушкой: выводит выбранный контур в лог.
Сервер для приложения не настраивается.

## Документация

Workflow `.github/workflows/docs.yml` собирает Docusaurus при изменениях
документации в PR и main. Публикация в GitHub Pages выполняется только
из main, в том числе при ручном запуске на этой ветке.

Первичная настройка: Settings → Pages → Build and deployment → Source → GitHub Actions.

Для локальной проверки нужны Node.js 22 и npm:

```bash
cd website
npm ci
npm run build
npm run serve
```
