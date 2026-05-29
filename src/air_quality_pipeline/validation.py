from __future__ import annotations

from collections.abc import Iterable

from pydantic import ValidationError

from air_quality_pipeline.rust_validator import ValueValidator, create_value_validator
from air_quality_pipeline.schemas import WindowAggregate


class ValidationService:
    """Validates incoming records and isolates invalid payloads from analytics."""

    def __init__(self, value_validator: ValueValidator | None = None) -> None:
        self._value_validator = value_validator or create_value_validator()

    def validate_many(self, rows: Iterable[dict[str, object]]) -> list[WindowAggregate]:
        valid: list[WindowAggregate] = []
        for row in rows:
            try:
                aggregate = WindowAggregate.model_validate(row)
            except ValidationError:
                continue
            values_are_valid = all(
                self._value_validator.is_valid(aggregate.parameter, value)
                for value in (aggregate.min_value, aggregate.avg_value, aggregate.max_value)
            )
            if values_are_valid:
                valid.append(aggregate)
        return valid
