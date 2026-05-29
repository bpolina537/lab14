from __future__ import annotations

import asyncio

import polars as pl
import streamlit as st

from air_quality_pipeline.arrow_client import ArrowClient
from air_quality_pipeline.config import load_settings


def render_dashboard() -> None:
    """Render a real-time Streamlit dashboard backed by the Arrow endpoint."""

    settings = load_settings()
    st.set_page_config(page_title="Мониторинг качества воздуха", layout="wide")
    st.title("Мониторинг качества воздуха")
    table = asyncio.run(ArrowClient(settings.collector_arrow_url).fetch_table())
    frame = pl.from_arrow(table)
    if frame.is_empty():
        st.info("Данные ещё не поступили")
        return
    parameter = st.selectbox("Показатель", sorted(frame["parameter"].unique().to_list()))
    filtered = frame.filter(pl.col("parameter") == parameter)
    st.metric("Окон агрегации", filtered.height)
    st.line_chart(filtered.sort("window_start").to_pandas(), x="window_start", y="avg_value", color="city")
    st.dataframe(filtered.sort("window_start", descending=True).to_pandas(), use_container_width=True)


if __name__ == "__main__":
    render_dashboard()
