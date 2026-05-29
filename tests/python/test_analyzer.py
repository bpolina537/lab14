from __future__ import annotations

from datetime import UTC, datetime

from air_quality_pipeline.analyzer import AirQualityAnalyzer
from air_quality_pipeline.schemas import WindowAggregate


def test_analyzer_removes_duplicates_and_aggregates_by_parameter() -> None:
    analyzer = AirQualityAnalyzer()
    records = [
        aggregate("pm25", 10.0),
        aggregate("pm25", 12.0),
        aggregate("no2", 20.0),
    ]
    frame = analyzer.to_dataframe(records)
    cleaned = analyzer.clean(frame)
    summary = analyzer.aggregate_by_parameter(cleaned)

    assert cleaned.height == 2
    assert set(summary["parameter"].to_list()) == {"pm25", "no2"}
    assert all(value > 0 for value in summary["samples"].to_list())


def aggregate(parameter: str, value: float) -> WindowAggregate:
    return WindowAggregate(
        window_start=datetime(2026, 5, 29, 9, 0, tzinfo=UTC),
        window_end=datetime(2026, 5, 29, 9, 1, tzinfo=UTC),
        source_key=f"London:Road:{parameter}",
        city="London",
        location="Road",
        parameter=parameter,
        unit="ug/m3",
        count=2,
        min_value=value - 1,
        max_value=value + 1,
        avg_value=value,
        latitude=51.5,
        longitude=-0.1,
    )
