from __future__ import annotations

from collections.abc import Iterable

from pydantic import ValidationError

from air_quality_pipeline.schemas import WindowAggregate


class ValidationService:
    """Validates incoming records and isolates invalid payloads from analytics."""

    def validate_many(self, rows: Iterable[dict[str, object]]) -> list[WindowAggregate]:
        valid: list[WindowAggregate] = []
        for row in rows:
            try:
                valid.append(WindowAggregate.model_validate(row))
            except ValidationError:
                continue
        return valid
