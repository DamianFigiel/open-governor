from contextlib import asynccontextmanager

from fastapi import FastAPI

from cost.attribution import router as cost_router
from killswitch.engine import router as killswitch_router


@asynccontextmanager
async def lifespan(app: FastAPI):
    yield


app = FastAPI(
    title="Open Governor FinOps Engine",
    version="0.1.0",
    lifespan=lifespan,
)

app.include_router(cost_router, prefix="/api/v1/costs", tags=["costs"])
app.include_router(killswitch_router, prefix="/api/v1/killswitch", tags=["killswitch"])


@app.get("/health")
async def health():
    return {"status": "ok"}
