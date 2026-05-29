from __future__ import annotations

from datetime import UTC, datetime
from typing import Annotated

from pydantic import BaseModel, ConfigDict, Field, field_validator, model_validator

NonEmptyString = Annotated[str, Field(min_length=1, max_length=256)]


class WindowAggregate(BaseModel):
    """Validated tumbling-window aggregate produced by the Go collector."""

    model_config = ConfigDict(str_strip_whitespace=True)

    window_start: datetime
    window_end: datetime
    source_key: NonEmptyString
    city: NonEmptyString
    location: NonEmptyString
    parameter: NonEmptyString
    unit: NonEmptyString
    count: Annotated[int, Field(ge=1)]
    min_value: Annotated[float, Field(ge=-1000.0, le=10000.0)]
    max_value: Annotated[float, Field(ge=-1000.0, le=10000.0)]
    avg_value: Annotated[float, Field(ge=-1000.0, le=10000.0)]
    latitude: Annotated[float, Field(ge=-90.0, le=90.0)]
    longitude: Annotated[float, Field(ge=-180.0, le=180.0)]

    @field_validator("window_start", "window_end")
    @classmethod
    def require_timezone(cls, value: datetime) -> datetime:
        if value.tzinfo is None or value.utcoffset() is None:
            raise ValueError("datetime must be timezone-aware")
        return value.astimezone(UTC)

    @model_validator(mode="after")
    def validate_ranges(self) -> WindowAggregate:
        if self.window_end <= self.window_start:
            raise ValueError("window_end must be greater than window_start")
        if self.min_value > self.avg_value or self.avg_value > self.max_value:
            raise ValueError("avg_value must be between min_value and max_value")
        return self


class AnalysisSummary(BaseModel):
    """Compact response returned by API and CLI analysis commands."""

    model_config = ConfigDict(str_strip_whitespace=True)

    rows: Annotated[int, Field(ge=0)]
    parquet_path: str
    polars_ms: Annotated[float, Field(ge=0.0)]
    duckdb_ms: Annotated[float, Field(ge=0.0)]
