from __future__ import annotations

from datetime import UTC, datetime

import pytest
from pydantic import ValidationError

from air_quality_pipeline.schemas import WindowAggregate


def valid_payload() -> dict[str, object]:
    return {
        "window_start": datetime(2026, 5, 29, 9, 0, tzinfo=UTC),
        "window_end": datetime(2026, 5, 29, 9, 1, tzinfo=UTC),
        "source_key": "London:Road:pm25",
        "city": "London",
        "location": "Road",
        "parameter": "pm25",
        "unit": "ug/m3",
        "count": 3,
        "min_value": 10.0,
        "max_value": 20.0,
        "avg_value": 15.0,
        "latitude": 51.5,
        "longitude": -0.1,
    }


def test_window_aggregate_accepts_valid_payload() -> None:
    aggregate = WindowAggregate.model_validate(valid_payload())

    assert aggregate.count == 3
    assert aggregate.window_start.tzinfo is not None


def test_window_aggregate_rejects_naive_datetime() -> None:
    payload = valid_payload()
    payload["window_start"] = datetime(2026, 5, 29, 9, 0)

    with pytest.raises(ValidationError):
        WindowAggregate.model_validate(payload)


def test_window_aggregate_rejects_average_outside_range() -> None:
    payload = valid_payload()
    payload["avg_value"] = 50.0

    with pytest.raises(ValidationError):
        WindowAggregate.model_validate(payload)
