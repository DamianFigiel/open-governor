from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    governor_env: str = "dev"
    clickhouse_host: str = "localhost"
    clickhouse_port: int = 8123
    clickhouse_user: str = "default"
    clickhouse_password: str = ""
    clickhouse_db: str = "open_governor"
    redis_host: str = "localhost"
    redis_port: int = 6379
    redis_password: str = ""
    nats_url: str = "nats://localhost:4222"
    postgres_host: str = "localhost"
    postgres_port: int = 5432
    postgres_user: str = "governor"
    postgres_password: str = "governor_secret"
    postgres_db: str = "open_governor"
    finops_port: int = 8084

    class Config:
        env_file = ".env"


settings = Settings()
