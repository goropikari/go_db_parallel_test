FROM mcr.microsoft.com/devcontainers/go:1-1.24-bookworm

RUN apt-get update && \
    apt-get install -y \
    default-mysql-client \
    && rm -rf /var/lib/apt/lists/*