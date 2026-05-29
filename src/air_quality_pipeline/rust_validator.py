from __future__ import annotations

from typing import Protocol

try:
    from air_quality_validator import validate_air_quality_value as rust_validate_air_quality_value
except ImportError:
    rust_validate_air_quality_value = None


class ValueValidator(Protocol):
    """Validates pollutant values independently from transport and storage."""

    def is_valid(self, parameter: str, value: float) -> bool:
        """Return true when the value is acceptable for the pollutant."""


class PythonValueValidator:
    """Pure Python fallback used when the optional Rust extension is not built."""

    def is_valid(self, parameter: str, value: float) -> bool:
        upper_bound = {
            "pm25": 500.0,
            "pm10": 600.0,
            "no2": 1000.0,
            "o3": 1000.0,
        }.get(parameter.lower(), 10000.0)
        return value == value and -1000.0 <= value <= upper_bound


class RustValueValidator:
    """Thin adapter around the PyO3 validation library."""

    def is_valid(self, parameter: str, value: float) -> bool:
        if rust_validate_air_quality_value is None:
            return PythonValueValidator().is_valid(parameter, value)
        return bool(rust_validate_air_quality_value(parameter.lower(), value))


def create_value_validator() -> ValueValidator:
    """Prefer Rust validation and gracefully fall back to Python."""

    if rust_validate_air_quality_value is None:
        return PythonValueValidator()
    return RustValueValidator()
