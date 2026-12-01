import asyncio
import json
import logging
import os
import random
import socket
import uuid
from typing import Optional

from fastapi import FastAPI, Header, HTTPException
from fastapi.responses import PlainTextResponse
from pydantic import BaseModel, Field

# Structured JSON logging for Kubernetes log collectors (Loki / Fluent Bit / OTel)
logging.basicConfig(level=logging.INFO, format="%(message)s")
logger = logging.getLogger("payments-service")

HOSTNAME = socket.gethostname()
EXPECTED_API_KEY = os.getenv("PAYMENT_API_KEY", "dev-secret-key")
SIMULATE_LATENCY_MS = int(os.getenv("SIMULATE_LATENCY_MS", "0"))
FAILURE_RATE = float(os.getenv("FAILURE_RATE", "0.0"))

app = FastAPI(title="payments-service", version="0.1.0")

metrics = {
    "charges_total": 0,
    "charges_failed": 0,
}


class ChargeRequest(BaseModel):
    item: str = Field(..., min_length=1)
    amount: float = Field(..., gt=0)


def log_json(event: str, **kwargs):
    payload = {"service": "payments-service", "pod": HOSTNAME, "event": event, **kwargs}
    logger.info(json.dumps(payload))


@app.get("/healthz")
async def healthz():
    return {"status": "alive", "pod": HOSTNAME}


@app.get("/readyz")
async def readyz():
    return {"status": "ready", "pod": HOSTNAME}


@app.get("/metrics", response_class=PlainTextResponse)
async def get_metrics():
    return (
        "# HELP payments_charges_total Total payment charges processed.\n"
        "# TYPE payments_charges_total counter\n"
        f"payments_charges_total {metrics['charges_total']}\n"
        "# HELP payments_charges_failed_total Total payment charges that failed.\n"
        "# TYPE payments_charges_failed_total counter\n"
        f"payments_charges_failed_total {metrics['charges_failed']}\n"
    )


@app.post("/payments/charge")
async def charge_payment(
    payload: ChargeRequest,
    x_api_key: Optional[str] = Header(default=None),
):
    if x_api_key != EXPECTED_API_KEY:
        metrics["charges_failed"] += 1
        log_json("unauthorized_charge_attempt")
        raise HTTPException(status_code=401, detail="invalid API key")

    if SIMULATE_LATENCY_MS > 0:
        await asyncio.sleep(SIMULATE_LATENCY_MS / 1000.0)

    if FAILURE_RATE > 0 and random.random() < FAILURE_RATE:
        metrics["charges_failed"] += 1
        log_json("simulated_payment_failure", item=payload.item, amount=payload.amount)
        raise HTTPException(status_code=503, detail="simulated upstream payment gateway error")

    metrics["charges_total"] += 1
    payment_id = f"pay-{uuid.uuid4().hex[:10]}"
    log_json("payment_approved", payment_id=payment_id, item=payload.item, amount=payload.amount)

    return {
        "payment_id": payment_id,
        "status": "approved",
        "handled_by": HOSTNAME,
    }
