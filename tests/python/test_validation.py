from __future__ import annotations

from air_quality_pipeline.validation import ValidationService


class RejectExtremeValues:
    def is_valid(self, parameter: str, value: float) -> bool:
        return value < 100.0


def test_validation_service_uses_value_validator() -> None:
    payload = {
        "window_start": "2026-05-29T09:00:00Z",
        "window_end": "2026-05-29T09:01:00Z",
        "source_key": "London:Road:pm25",
        "city": "London",
        "location": "Road",
        "parameter": "pm25",
        "unit": "ug/m3",
        "count": 3,
        "min_value": 10.0,
        "avg_value": 50.0,
        "latitude": 51.5,
        "longitude": -0.1,
    }
    payload["max_value"] = 150.0

    result = ValidationService(value_validator=RejectExtremeValues()).validate_many([payload])

    assert result == []
