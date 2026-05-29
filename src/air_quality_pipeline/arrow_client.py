from __future__ import annotations

from io import BytesIO

import httpx
import pyarrow as pa
import pyarrow.ipc as ipc


class ArrowClient:
    """Downloads Arrow IPC streams exposed by the Go collector."""

    def __init__(self, url: str, timeout: float = 10.0) -> None:
        self._url = url
        self._timeout = timeout

    async def fetch_table(self) -> pa.Table:
        async with httpx.AsyncClient(timeout=self._timeout) as client:
            response = await client.get(self._url)
            response.raise_for_status()
        reader = ipc.open_stream(BytesIO(response.content))
        return reader.read_all()
