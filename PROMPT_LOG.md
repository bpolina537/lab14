# PROMPT_LOG

## Использованные AI-инструменты

- Codex GPT-5 в роли senior software engineer, архитектора и code reviewer.

## Исходный промпт

Пользователь попросил реализовать лабораторную работу №14 по теме "Разработка конвейеров обработки данных на Python и Go" для варианта 20: "Мониторинг качества воздуха | OpenAQ API | повышенная сложность". Дополнительно были указаны требования преподавателя: код в `src/`, тесты в `tests/`, README на русском, PROMPT_LOG, Docker Compose, чистая архитектура, SOLID, graceful shutdown, structured logging, тестируемость, Conventional Commits, отсутствие секретов и временных артефактов.

## Что сгенерировал ИИ

- Go-сборщик качества воздуха:
  - OpenAQ HTTP-клиент;
  - синтетический fallback при недоступности API;
  - распределение источников через etcd;
  - статическое шардирование как graceful degradation;
  - tumbling-window агрегация;
  - JSONL-запись;
  - NATS-публикация;
  - Apache Arrow IPC endpoint;
  - `/healthz`, `/metrics`, `/stats`;
  - graceful shutdown по SIGINT/SIGTERM.
- Python-пакет аналитики:
  - Pydantic-схемы;
  - сервис валидации;
  - Polars-очистка и агрегации;
  - сохранение Parquet;
  - DuckDB SQL-анализ;
  - Plotly-визуализации;
  - FastAPI app factory;
  - Streamlit dashboard;
  - asyncio/aiohttp benchmark collector;
  - NATS realtime consumer со sliding-window статистикой;
  - benchmark Go vs Python с JSON/SVG-результатами.
- Rust/PyO3-валидатор диапазонов значений, подключенный в Python validation service.
- Dockerfile для Go и Python сервисов.
- `docker-compose.yml` с etcd, NATS, collector, analyzer API и dashboard.
- Kubernetes Deployment, Service и HPA.
- Go и Python тесты.
- README.md, `.env.example`, `.gitignore`, `Makefile`, `pyproject.toml`.

## Проблемы и исправления вручную

- В исходной рабочей папке не было файлов, поэтому проект был создан с нуля.
- Чтобы конвейер запускался без реального ключа OpenAQ, добавлен синтетический fallback-клиент. Это устраняет runtime issue с недоступным или изменившимся внешним API.
- Чтобы несколько экземпляров сборщика не падали при недоступном etcd, добавлен fallback на статическое шардирование.
- Чтобы NATS не был обязательной точкой отказа, публикация в NATS заменяется на `NoopPublisher`, если брокер недоступен.
- Для dashboard данные читаются через Arrow endpoint, а не через захардкоженное количество агентов или локальные абсолютные пути.
- В тестах проверяются свойства агрегатов и валидации, а не хрупкие точные значения, зависящие от формул.
- Первичная ревизия показала, что Rust-библиотека была создана, но не использовалась runtime-кодом. Исправлено через `rust_validator.py` и dependency injection в `ValidationService`.
- Первичная ревизия показала, что потоковая часть была только на стороне Go publisher. Исправлено добавлением Python NATS consumer и sliding-window processor.
- Benchmark сначала использовал локальный HTTP server, но в sandbox bind-порт был запрещён. Исправлено на устойчивую синтетическую конкурентную нагрузку без открытия портов; HTTP/aiohttp collector оставлен отдельно.

## Runtime issues, учтенные при генерации

- OpenAQ API может требовать API key или вернуть пустой ответ.
- Сетевые зависимости в учебной среде могут быть недоступны.
- При SIGINT/SIGTERM нужно записать накопленные окна и корректно закрыть ресурсы.
- Docker Compose должен использовать named volumes и healthchecks.
- Python-тесты не должны поднимать реальный сервер.

## Улучшения после генерации

- Разделены transport, business logic, configuration и infrastructure packages.
- Добавлен `create_app()` для FastAPI.
- Добавлены timezone-aware datetime checks.
- Добавлены typed settings и Pydantic Field constraints.
- Добавлены health endpoints и Prometheus-style metrics.
- Добавлена документация по сборке, запуску, API и архитектуре.
