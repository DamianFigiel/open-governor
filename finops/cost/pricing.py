from dataclasses import dataclass


@dataclass
class ModelPricing:
    input_cost_per_token: float
    output_cost_per_token: float


PRICING_TABLE: dict[str, dict[str, ModelPricing]] = {
    "openai": {
        "gpt-4o": ModelPricing(2.50 / 1_000_000, 10.00 / 1_000_000),
        "gpt-4o-mini": ModelPricing(0.15 / 1_000_000, 0.60 / 1_000_000),
        "gpt-4-turbo": ModelPricing(10.00 / 1_000_000, 30.00 / 1_000_000),
        "gpt-3.5-turbo": ModelPricing(0.50 / 1_000_000, 1.50 / 1_000_000),
        "o1": ModelPricing(15.00 / 1_000_000, 60.00 / 1_000_000),
        "o1-mini": ModelPricing(3.00 / 1_000_000, 12.00 / 1_000_000),
    },
    "anthropic": {
        "claude-3.5-sonnet": ModelPricing(3.00 / 1_000_000, 15.00 / 1_000_000),
        "claude-3-opus": ModelPricing(15.00 / 1_000_000, 75.00 / 1_000_000),
        "claude-3-haiku": ModelPricing(0.25 / 1_000_000, 1.25 / 1_000_000),
    },
    "google": {
        "gemini-1.5-pro": ModelPricing(1.25 / 1_000_000, 5.00 / 1_000_000),
        "gemini-1.5-flash": ModelPricing(0.075 / 1_000_000, 0.30 / 1_000_000),
    },
}

DEFAULT_PRICING = ModelPricing(1.00 / 1_000_000, 3.00 / 1_000_000)


def calculate_cost(
    provider: str, model: str, prompt_tokens: int, completion_tokens: int
) -> float:
    pricing = PRICING_TABLE.get(provider, {}).get(model, DEFAULT_PRICING)
    return (
        prompt_tokens * pricing.input_cost_per_token
        + completion_tokens * pricing.output_cost_per_token
    )
