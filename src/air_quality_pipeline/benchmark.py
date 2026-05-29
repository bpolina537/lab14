from __future__ import annotations

import argparse
import asyncio
import json
import os
import subprocess
import time
from dataclasses import asdict, dataclass
from pathlib import Path

from air_quality_pipeline.python_collector import BenchmarkResult, collect_simulated


@dataclass(frozen=True, slots=True)
class ComparisonReport:
    go: dict[str, object]
    python: BenchmarkResult


def run_comparison(requests: int, concurrency: int, output_dir: Path) -> ComparisonReport:
    """Run comparable local Go and Python HTTP collection benchmarks."""

    output_dir.mkdir(parents=True, exist_ok=True)
    go_result = _run_go_benchmark(requests, concurrency)
    python_result = asyncio.run(_run_python_benchmark(requests, concurrency))
    report = ComparisonReport(go=go_result, python=python_result)

    json_path = output_dir / "benchmark_go_vs_python.json"
    json_path.write_text(
        json.dumps({"go": report.go, "python": asdict(report.python)}, indent=2),
        encoding="utf-8",
    )
    _save_chart(report, output_dir / "benchmark_go_vs_python.svg")
    return report


def _run_go_benchmark(requests: int, concurrency: int) -> dict[str, object]:
    env = os.environ.copy()
    env.setdefault("GOCACHE", "/private/tmp/go-build")
    env.setdefault("GOMODCACHE", "/private/tmp/gomodcache")
    completed = subprocess.run(
        [
            "go",
            "run",
            "./src/go/cmd/benchmark",
            "-requests",
            str(requests),
            "-concurrency",
            str(concurrency),
        ],
        check=True,
        capture_output=True,
        env=env,
        text=True,
    )
    return json.loads(completed.stdout)


async def _run_python_benchmark(requests: int, concurrency: int) -> BenchmarkResult:
    return await collect_simulated(requests=requests, concurrency=concurrency)


def _save_chart(report: ComparisonReport, path: Path) -> None:
    go_value = float(report.go["requests_per_second"])
    python_value = report.python.requests_per_second
    max_value = max(go_value, python_value, 1.0)
    go_width = int(420 * go_value / max_value)
    python_width = int(420 * python_value / max_value)
    svg = f"""<svg xmlns="http://www.w3.org/2000/svg" width="640" height="240" viewBox="0 0 640 240">
  <rect width="640" height="240" fill="#ffffff"/>
  <text x="32" y="36" font-family="Arial" font-size="20" font-weight="700">Go vs Python collection benchmark</text>
  <text x="32" y="86" font-family="Arial" font-size="14">Go</text>
  <rect x="160" y="68" width="{go_width}" height="28" fill="#2563eb"/>
  <text x="{170 + go_width}" y="88" font-family="Arial" font-size="13">{go_value:.2f} req/s</text>
  <text x="32" y="142" font-family="Arial" font-size="14">Python asyncio</text>
  <rect x="160" y="124" width="{python_width}" height="28" fill="#16a34a"/>
  <text x="{170 + python_width}" y="144" font-family="Arial" font-size="13">{python_value:.2f} req/s</text>
  <text x="32" y="204" font-family="Arial" font-size="12" fill="#475569">
    Synthetic concurrent workload, same requests and concurrency.
  </text>
</svg>
"""
    path.write_text(svg, encoding="utf-8")


def main() -> None:
    parser = argparse.ArgumentParser(description="Compare Go and Python collectors on local HTTP workload")
    parser.add_argument("--requests", type=int, default=200)
    parser.add_argument("--concurrency", type=int, default=20)
    parser.add_argument("--output-dir", type=Path, default=Path("reports"))
    args = parser.parse_args()
    started = time.perf_counter()
    report = run_comparison(args.requests, args.concurrency, args.output_dir)
    elapsed_ms = (time.perf_counter() - started) * 1000
    print(
        json.dumps({"report": {"go": report.go, "python": asdict(report.python)}, "elapsed_ms": elapsed_ms}, indent=2)
    )


if __name__ == "__main__":
    main()
