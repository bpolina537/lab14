FROM python:3.12-slim AS runtime

ENV PYTHONDONTWRITEBYTECODE=1 \
    PYTHONUNBUFFERED=1 \
    PYTHONPATH=/app/src

WORKDIR /app
RUN addgroup --system app && adduser --system --ingroup app app
COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt
COPY src/air_quality_pipeline ./src/air_quality_pipeline
USER app
EXPOSE 8000
CMD ["uvicorn", "air_quality_pipeline.api:app", "--host", "0.0.0.0", "--port", "8000"]
