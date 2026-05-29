from __future__ import annotations

import argparse
from pathlib import Path

from air_quality_pipeline.analyzer import AirQualityAnalyzer
from air_quality_pipeline.config import load_settings
from air_quality_pipeline.visualization import VisualizationService


def main() -> None:
    parser = argparse.ArgumentParser(description="Analyze air quality windows produced by Go collector")
    parser.add_argument("--jsonl", default=None, help="Path to JSONL aggregates")
    parser.add_argument("--parquet", default=None, help="Output Parquet path")
    parser.add_argument("--charts", action="store_true", help="Generate Plotly HTML charts")
    args = parser.parse_args()

    settings = load_settings()
    jsonl_path = settings.jsonl_path if args.jsonl is None else Path(args.jsonl)
    parquet_path = settings.parquet_path if args.parquet is None else Path(args.parquet)

    analyzer = AirQualityAnalyzer()
    summary = analyzer.run(jsonl_path, parquet_path)
    print(summary.model_dump_json(indent=2))
    if args.charts:
        frame = analyzer.clean(analyzer.load_jsonl(jsonl_path))
        paths = VisualizationService().save_charts(frame, settings.report_dir)
        for path in paths:
            print(path)


if __name__ == "__main__":
    main()
