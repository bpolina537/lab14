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


async def collect_urls(urls: list[str], timeout: float = 5.0, concurrency: int | None = None) -> BenchmarkResult:
    """Collect URLs with asyncio/aiohttp for Go-vs-Python performance comparison."""

    started = time.perf_counter()
    client_timeout = aiohttp.ClientTimeout(total=timeout)
    semaphore = asyncio.Semaphore(concurrency or max(len(urls), 1))
    async with aiohttp.ClientSession(timeout=client_timeout) as session:
        await asyncio.gather(*[_fetch_limited(session, semaphore, url) for url in urls], return_exceptions=True)
    elapsed_ms = (time.perf_counter() - started) * 1000
    return BenchmarkResult(
        requests=len(urls),
        elapsed_ms=elapsed_ms,
        requests_per_second=len(urls) / max(elapsed_ms / 1000, 0.001),
    )


async def collect_simulated(requests: int, delay: float = 0.01, concurrency: int = 20) -> BenchmarkResult:
    """Run a deterministic async collection workload without binding network ports."""

    started = time.perf_counter()
    semaphore = asyncio.Semaphore(concurrency)
    await asyncio.gather(*[_simulate_one(semaphore, delay) for _ in range(requests)])
    elapsed_ms = (time.perf_counter() - started) * 1000
    return BenchmarkResult(
        requests=requests,
        elapsed_ms=elapsed_ms,
        requests_per_second=requests / max(elapsed_ms / 1000, 0.001),
    )


async def _fetch_limited(session: aiohttp.ClientSession, semaphore: asyncio.Semaphore, url: str) -> int:
    async with semaphore:
        return await _fetch(session, url)


async def _simulate_one(semaphore: asyncio.Semaphore, delay: float) -> None:
    async with semaphore:
        await asyncio.sleep(delay)


async def _fetch(session: aiohttp.ClientSession, url: str) -> int:
    async with session.get(url) as response:
        await response.read()
        return response.status
