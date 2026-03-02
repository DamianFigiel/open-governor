import asyncio
import json
import logging

import nats
from nats.js.api import ConsumerConfig, DeliverPolicy

from config import settings
from cost.pricing import calculate_cost
from cost.aggregator import CostAggregator

logger = logging.getLogger(__name__)


class NATSConsumer:
    def __init__(self):
        self.nc = None
        self.js = None
        self.aggregator = CostAggregator()
        self._running = False

    async def connect(self):
        self.nc = await nats.connect(settings.nats_url)
        self.js = self.nc.jetstream()

    async def start(self):
        self._running = True
        await self.connect()

        sub = await self.js.subscribe(
            "governor.requests",
            durable="finops-consumer",
            config=ConsumerConfig(deliver_policy=DeliverPolicy.NEW),
        )

        logger.info("FinOps NATS consumer started")

        while self._running:
            try:
                msgs = await sub.fetch(batch=100, timeout=5)
                for msg in msgs:
                    await self.process_request(msg)
                    await msg.ack()
            except nats.errors.TimeoutError:
                if self.aggregator._buckets:
                    await self.flush_aggregates()
            except Exception as e:
                logger.error(f"consumer error: {e}")
                await asyncio.sleep(1)

    async def process_request(self, msg):
        try:
            data = json.loads(msg.data)
            cost = calculate_cost(
                data.get("provider", ""),
                data.get("model", ""),
                data.get("prompt_tokens", 0),
                data.get("completion_tokens", 0),
            )
            data["cost_usd"] = cost

            self.aggregator.add(
                agent_id=data.get("agent_id", ""),
                team_id=data.get("team_id", ""),
                project_id=data.get("project_id", ""),
                cost=cost,
                tokens=data.get("total_tokens", 0),
            )
        except Exception as e:
            logger.error(f"failed to process request: {e}")

    async def flush_aggregates(self):
        buckets = self.aggregator.flush()
        for bucket in buckets:
            logger.debug(
                f"cost aggregate: agent={bucket.agent_id} "
                f"cost={bucket.total_cost:.6f} tokens={bucket.total_tokens}"
            )

    async def stop(self):
        self._running = False
        if self.nc:
            await self.nc.close()
