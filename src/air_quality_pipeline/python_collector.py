from __future__ import annotations

import asyncio
import time
from dataclasses import dataclass

import aiohttp


@dataclass(frozen=True, slots=True)
class BenchmarkResult:
    requests: int
    elapsed_ms: float
    requests_per_second: float


async def collect_urls(urls: list[str], timeout: float = 5.0) -> BenchmarkResult:
    """Collect URLs with asyncio/aiohttp for Go-vs-Python performance comparison."""

    started = time.perf_counter()
    client_timeout = aiohttp.ClientTimeout(total=timeout)
    async with aiohttp.ClientSession(timeout=client_timeout) as session:
        await asyncio.gather(*[_fetch(session, url) for url in urls], return_exceptions=True)
    elapsed_ms = (time.perf_counter() - started) * 1000
    return BenchmarkResult(
        requests=len(urls),
        elapsed_ms=elapsed_ms,
        requests_per_second=len(urls) / max(elapsed_ms / 1000, 0.001),
    )


async def _fetch(session: aiohttp.ClientSession, url: str) -> int:
    async with session.get(url) as response:
        await response.read()
        return response.status
