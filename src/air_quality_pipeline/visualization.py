from __future__ import annotations

from pathlib import Path

import plotly.express as px
import polars as pl


class VisualizationService:
    """Builds reproducible HTML charts for the air quality pipeline."""

    def save_charts(self, frame: pl.DataFrame, output_dir: Path) -> list[Path]:
        output_dir.mkdir(parents=True, exist_ok=True)
        if frame.is_empty():
            return []

        time_series = frame.sort("window_start").to_pandas()
        time_chart = px.line(
            time_series,
            x="window_start",
            y="avg_value",
            color="parameter",
            line_dash="city",
            title="Среднее значение загрязнителей по окнам",
        )
        histogram = px.histogram(
            time_series,
            x="avg_value",
            color="parameter",
            nbins=30,
            title="Распределение средних значений",
        )

        time_path = output_dir / "air_quality_timeseries.html"
        histogram_path = output_dir / "air_quality_histogram.html"
        time_chart.write_html(time_path)
        histogram.write_html(histogram_path)
        return [time_path, histogram_path]
