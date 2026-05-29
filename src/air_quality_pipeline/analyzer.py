from __future__ import annotations

import json
import time
from pathlib import Path
from typing import Any

import duckdb
import polars as pl

from air_quality_pipeline.schemas import AnalysisSummary, WindowAggregate
from air_quality_pipeline.validation import ValidationService


class AirQualityAnalyzer:
    """Transforms validated window aggregates with Polars and DuckDB."""

    def __init__(self, validation_service: ValidationService | None = None) -> None:
        self._validation_service = validation_service or ValidationService()

    def load_jsonl(self, path: Path) -> pl.DataFrame:
        rows: list[dict[str, Any]] = []
        if not path.exists():
            return pl.DataFrame(schema=self._schema())
        with path.open("r", encoding="utf-8") as file:
            for line in file:
                line = line.strip()
                if line:
                    rows.append(json.loads(line))
        records = self._validation_service.validate_many(rows)
        return self.to_dataframe(records)

    def to_dataframe(self, records: list[WindowAggregate]) -> pl.DataFrame:
        if not records:
            return pl.DataFrame(schema=self._schema())
        return pl.DataFrame([record.model_dump(mode="json") for record in records]).with_columns(
            pl.col("window_start").str.to_datetime(time_zone="UTC"),
            pl.col("window_end").str.to_datetime(time_zone="UTC"),
        )

    def clean(self, frame: pl.DataFrame) -> pl.DataFrame:
        if frame.is_empty():
            return frame
        return (
            frame.unique(subset=["window_start", "source_key", "parameter"], keep="last")
            .drop_nulls(["avg_value", "city", "parameter"])
            .with_columns(
                pl.col("city").str.strip_chars(),
                pl.col("location").str.strip_chars(),
                pl.col("parameter").str.to_lowercase(),
            )
            .sort(["window_start", "city", "parameter"])
        )

    def aggregate_by_parameter(self, frame: pl.DataFrame) -> pl.DataFrame:
        if frame.is_empty():
            return pl.DataFrame(schema={"parameter": pl.String, "samples": pl.Int64, "avg_value": pl.Float64})
        return (
            frame.group_by("parameter")
            .agg(
                pl.col("count").sum().alias("samples"),
                pl.col("avg_value").mean().alias("avg_value"),
                pl.col("min_value").min().alias("min_value"),
                pl.col("max_value").max().alias("max_value"),
            )
            .sort("avg_value", descending=True)
        )

    def save_parquet(self, frame: pl.DataFrame, path: Path) -> None:
        path.parent.mkdir(parents=True, exist_ok=True)
        frame.write_parquet(path)

    def query_duckdb(self, parquet_path: Path) -> pl.DataFrame:
        if not parquet_path.exists():
            return pl.DataFrame(schema={"city": pl.String, "parameter": pl.String, "avg_air_quality": pl.Float64})
        with duckdb.connect(":memory:") as connection:
            result = connection.execute(
                """
                SELECT
                    city,
                    parameter,
                    SUM(count) AS samples,
                    AVG(avg_value) AS avg_air_quality,
                    MIN(min_value) AS min_air_quality,
                    MAX(max_value) AS max_air_quality
                FROM read_parquet(?)
                WHERE count > 0
                GROUP BY city, parameter
                ORDER BY avg_air_quality DESC, samples DESC
                """,
                [str(parquet_path)],
            ).pl()
        return result

    def run(self, jsonl_path: Path, parquet_path: Path) -> AnalysisSummary:
        started = time.perf_counter()
        cleaned = self.clean(self.load_jsonl(jsonl_path))
        polars_ms = (time.perf_counter() - started) * 1000
        self.save_parquet(cleaned, parquet_path)

        started = time.perf_counter()
        _ = self.query_duckdb(parquet_path)
        duckdb_ms = (time.perf_counter() - started) * 1000

        return AnalysisSummary(
            rows=cleaned.height,
            parquet_path=str(parquet_path),
            polars_ms=polars_ms,
            duckdb_ms=duckdb_ms,
        )

    @staticmethod
    def _schema() -> dict[str, pl.DataType]:
        return {
            "window_start": pl.Datetime(time_zone="UTC"),
            "window_end": pl.Datetime(time_zone="UTC"),
            "source_key": pl.String,
            "city": pl.String,
            "location": pl.String,
            "parameter": pl.String,
            "unit": pl.String,
            "count": pl.Int64,
            "min_value": pl.Float64,
            "max_value": pl.Float64,
            "avg_value": pl.Float64,
            "latitude": pl.Float64,
            "longitude": pl.Float64,
        }
