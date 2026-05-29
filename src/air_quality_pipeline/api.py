from __future__ import annotations

from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from typing import Annotated

from fastapi import Depends, FastAPI

from air_quality_pipeline.analyzer import AirQualityAnalyzer
from air_quality_pipeline.config import Settings, load_settings
from air_quality_pipeline.schemas import AnalysisSummary


def get_settings() -> Settings:
    return load_settings()


def get_analyzer() -> AirQualityAnalyzer:
    return AirQualityAnalyzer()


@asynccontextmanager
async def lifespan(app: FastAPI) -> AsyncIterator[None]:
    app.state.service_name = "air-quality-analyzer"
    yield


def create_app() -> FastAPI:
    """Create the FastAPI application without module-level mutable state."""

    app = FastAPI(title="Lab14 Air Quality Analyzer", version="1.0.0", lifespan=lifespan)

    @app.get("/healthz")
    async def healthz() -> dict[str, str]:
        return {"status": "ok"}

    @app.post("/analysis/run", response_model=AnalysisSummary)
    async def run_analysis(
        settings: Annotated[Settings, Depends(get_settings)],
        analyzer: Annotated[AirQualityAnalyzer, Depends(get_analyzer)],
    ) -> AnalysisSummary:
        return analyzer.run(settings.jsonl_path, settings.parquet_path)

    return app


app = create_app()
