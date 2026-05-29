# Лабораторная работа №14

## Данные студента

- ФИО: Бондаренко Полина
- Группа: 221331
- Номер лабораторной работы: 14
- Вариант: 20
- Тип варианта: повышенная сложность
- Тема: мониторинг качества воздуха
- Источник данных: OpenAQ API

## Описание программы

Проект реализует production-like конвейер обработки данных качества воздуха:

`Go-сборщик -> tumbling-window агрегация -> JSONL/NATS/Apache Arrow -> Python Polars -> Parquet -> DuckDB -> Plotly/Streamlit`.

Go-сервис параллельно опрашивает OpenAQ API по нескольким городам и показателям, распределяет источники между экземплярами через etcd, агрегирует измерения в окнах времени и публикует результаты в JSONL, NATS и Apache Arrow IPC endpoint. Если OpenAQ, etcd или NATS временно недоступны, сервис деградирует безопасно: использует синтетические учебные измерения, статическое шардирование или отключает потоковую публикацию.

Python-часть валидирует агрегаты через Pydantic, очищает данные в Polars, сохраняет Parquet, выполняет аналитические SQL-запросы через DuckDB, строит графики Plotly и предоставляет FastAPI/Streamlit-интерфейсы.

## Используемые технологии

- Go 1.22: сборщик, конкурентный опрос API, graceful shutdown, structured logging, HTTP health/metrics.
- etcd: координация нескольких экземпляров сборщика и распределение шардов.
- NATS: потоковая передача агрегированных окон.
- Apache Arrow IPC: передача агрегатов из Go в Python без JSON-промежуточного слоя.
- Python 3.11+: Polars, DuckDB, PyArrow, Pydantic, FastAPI, Streamlit, Plotly.
- Rust + PyO3: библиотека валидации диапазонов загрязнителей.
- Docker Compose: локальный запуск collector, analyzer API, dashboard, etcd, NATS.
- Kubernetes manifests: Deployment, Service и HPA для сборщика.

## Структура проекта

- `src/go/cmd/collector` - точка входа Go-сборщика.
- `src/go/pkg` - пакеты конфигурации, сбора, координации, агрегации, транспорта и HTTP-сервера.
- `src/air_quality_pipeline` - Python-пакет аналитики, API, Arrow-клиента и dashboard.
- `src/air_quality_pipeline/stream_processor.py` - NATS-потребитель и sliding-window обработка.
- `src/rust/air_quality_validator` - Rust/PyO3-валидатор.
- `tests/go` - Go-тесты ключевой бизнес-логики.
- `tests/python` - Python-тесты схем, анализа и API.
- `k8s` - Kubernetes-манифесты.

## Сборка

```bash
cp .env.example .env
go mod download
go build ./src/go/cmd/collector
python -m venv .venv
source .venv/bin/activate
pip install -r requirements-dev.txt
export PYTHONPATH=src
```

Docker-сборка:

```bash
docker compose build
```

## Запуск

Локальный запуск Go-сборщика:

```bash
cp .env.example .env
go run ./src/go/cmd/collector
```

Запуск всего конвейера:

```bash
cp .env.example .env
docker compose up --build
```

Запуск анализа JSONL -> Parquet -> DuckDB:

```bash
PYTHONPATH=src python -m air_quality_pipeline.cli --jsonl data/air_quality_windows.jsonl --parquet data/air_quality_windows.parquet --charts
```

Сравнение производительности Go и Python-сборщика:

```bash
PYTHONPATH=src python -m air_quality_pipeline.benchmark --requests 200 --concurrency 20 --output-dir reports
```

Команда создаёт `reports/benchmark_go_vs_python.json` и `reports/benchmark_go_vs_python.svg`.

Запуск FastAPI без Docker:

```bash
PYTHONPATH=src uvicorn air_quality_pipeline.api:app --host 0.0.0.0 --port 8000
```

Запуск Streamlit-dashboard:

```bash
streamlit run src/air_quality_pipeline/dashboard.py
```

## Примеры запросов/API

Проверка состояния сборщика:

```bash
curl http://localhost:8080/healthz
```

Метрики сборщика:

```bash
curl http://localhost:8080/metrics
```

Получение агрегатов в Apache Arrow IPC:

```bash
curl -o data/windows.arrow http://localhost:8080/arrow
```

Запуск анализа через FastAPI:

```bash
curl -X POST http://localhost:8000/analysis/run
```

Streamlit dashboard после `docker compose up` доступен по адресу:

```text
http://localhost:8501
```

## Повышенная сложность

В проекте реализованы обязательные элементы повышенной сложности:

- распределенный Go-сборщик с координацией через etcd;
- оконная tumbling-window агрегация в Go до передачи в Python;
- передача агрегатов через Apache Arrow IPC endpoint;
- Rust/PyO3-библиотека для валидации значений, подключенная в Python validation layer;
- Dockerfile для сервисов, Docker Compose и Kubernetes HPA;
- Python asyncio/aiohttp-сборщик и benchmark `Go vs Python` с JSON/SVG-результатами;
- потоковая передача через NATS и sliding-window обработка на стороне Python;
- Streamlit dashboard с обновляемыми данными из Arrow endpoint.

## Тесты

```bash
make test
```

Отдельно:

```bash
go test ./...
python -m pytest tests/python
```

## Примечания по конфигурации

Секреты не хранятся в репозитории. Для реального OpenAQ API можно указать `OPENAQ_API_KEY` в локальном `.env`. Если ключ не задан или API недоступен, сборщик использует синтетические измерения, чтобы лабораторный конвейер можно было запустить без внешних зависимостей.
