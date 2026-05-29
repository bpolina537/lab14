from __future__ import annotations

import os
from dataclasses import dataclass
from pathlib import Path


@dataclass(frozen=True, slots=True)
class Settings:
    jsonl_path: Path
    parquet_path: Path
    report_dir: Path
    collector_arrow_url: str
    nats_url: str | None
    nats_subject: str


def load_settings() -> Settings:
    """Load application settings from environment variables once."""

    return Settings(
        jsonl_path=Path(os.getenv("JSONL_PATH", "data/air_quality_windows.jsonl")),
        parquet_path=Path(os.getenv("PARQUET_PATH", "data/air_quality_windows.parquet")),
        report_dir=Path(os.getenv("REPORT_DIR", "reports")),
        collector_arrow_url=os.getenv("COLLECTOR_ARROW_URL", "http://collector:8080/arrow"),
        nats_url=os.getenv("NATS_URL"),
        nats_subject=os.getenv("NATS_SUBJECT", "air.quality.windows"),
    )
