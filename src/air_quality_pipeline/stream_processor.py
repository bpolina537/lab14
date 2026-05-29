from __future__ import annotations

import asyncio
import json
from collections import defaultdict, deque
from collections.abc import Callable
from dataclasses import dataclass, field
from datetime import UTC, datetime, timedelta

import nats

from air_quality_pipeline.schemas import WindowAggregate


@dataclass(frozen=True, slots=True)
class SlidingWindowStat:
    source_key: str
    parameter: str
    samples: int
    avg_value: float
    min_value: float
    max_value: float


@dataclass(slots=True)
class SlidingWindowProcessor:
    """Keeps recent NATS aggregates and calculates sliding-window statistics."""

    window: timedelta
    clock: Callable[[], datetime] = lambda: datetime.now(UTC)
    _items: deque[WindowAggregate] = field(default_factory=deque)

    def add(self, aggregate: WindowAggregate) -> list[SlidingWindowStat]:
        self._items.append(aggregate)
        self._evict_expired()
        return self.stats()

    def stats(self) -> list[SlidingWindowStat]:
        groups: dict[tuple[str, str], list[WindowAggregate]] = defaultdict(list)
        for item in self._items:
            groups[(item.source_key, item.parameter)].append(item)

        stats: list[SlidingWindowStat] = []
        for (source_key, parameter), items in groups.items():
            weighted_sum = sum(item.avg_value * item.count for item in items)
            samples = sum(item.count for item in items)
            stats.append(
                SlidingWindowStat(
                    source_key=source_key,
                    parameter=parameter,
                    samples=samples,
                    avg_value=weighted_sum / max(samples, 1),
                    min_value=min(item.min_value for item in items),
                    max_value=max(item.max_value for item in items),
                )
            )
        return sorted(stats, key=lambda item: (item.parameter, item.source_key))

    def _evict_expired(self) -> None:
        threshold = self.clock() - self.window
        while self._items and self._items[0].window_end < threshold:
            self._items.popleft()


class NATSRealtimeConsumer:
    """Consumes Go collector events from NATS and updates a sliding window."""

    def __init__(self, url: str, subject: str, processor: SlidingWindowProcessor) -> None:
        self._url = url
        self._subject = subject
        self._processor = processor

    async def run(self, stop_event: asyncio.Event) -> None:
        client = await nats.connect(self._url, name="lab14-air-quality-analyzer")

        async def handle_message(message: nats.aio.msg.Msg) -> None:
            payload = json.loads(message.data.decode("utf-8"))
            aggregate = WindowAggregate.model_validate(payload)
            self._processor.add(aggregate)

        subscription = await client.subscribe(self._subject, cb=handle_message)
        try:
            await stop_event.wait()
        finally:
            await subscription.unsubscribe()
            await client.drain()
