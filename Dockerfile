FROM golang:1.24 AS dev

WORKDIR /app
RUN apt-get update && apt install -y libsquashfs-dev