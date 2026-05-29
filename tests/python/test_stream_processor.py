from __future__ import annotations

from datetime import UTC, datetime, timedelta

from air_quality_pipeline.schemas import WindowAggregate
from air_quality_pipeline.stream_processor import SlidingWindowProcessor


def test_sliding_window_processor_evicts_old_items() -> None:
    now = datetime(2026, 5, 29, 12, 10, tzinfo=UTC)
    processor = SlidingWindowProcessor(window=timedelta(minutes=5), clock=lambda: now)

    processor.add(aggregate(now - timedelta(minutes=7), 10.0))
    stats = processor.add(aggregate(now - timedelta(minutes=1), 30.0))

    assert len(stats) == 1
    assert stats[0].samples == 2
    assert stats[0].avg_value == 30.0


def aggregate(window_start: datetime, value: float) -> WindowAggregate:
    return WindowAggregate(
        window_start=window_start,
        window_end=window_start + timedelta(minutes=1),
        source_key="London:Road:pm25",
        city="London",
        location="Road",
        parameter="pm25",
        unit="ug/m3",
        count=2,
        min_value=value - 1,
        max_value=value + 1,
        avg_value=value,
        latitude=51.5,
        longitude=-0.1,
    )
