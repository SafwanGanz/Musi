FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG NTGCALLS_VERSION=3.0.7
ARG NTGCALLS_SHA256=817bf6e070d96117ed3d9e96f61be1f922e699104ed9ab47a59e3b22dc1d2d6a
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl unzip && \
    mkdir -p /opt/ntgcalls && \
    curl -fsSL "https://github.com/pytgcalls/ntgcalls/releases/download/v${NTGCALLS_VERSION}/ntgcalls.linux-x86_64-shared_libs.zip" -o /tmp/ntgcalls.zip && \
    echo "${NTGCALLS_SHA256}  /tmp/ntgcalls.zip" | sha256sum -c - && \
    unzip -q /tmp/ntgcalls.zip -d /opt/ntgcalls && \
    rm /tmp/ntgcalls.zip && rm -rf /var/lib/apt/lists/*
RUN CGO_ENABLED=1 go build -o /out/musi ./cmd/musi

FROM python:3.13-slim-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates ffmpeg curl && \
    pip install --no-cache-dir yt-dlp && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/musi /usr/local/bin/musi
COPY --from=build /opt/ntgcalls/lib/libntgcalls.so /usr/local/lib/libntgcalls.so
COPY --from=build /opt/ntgcalls/LICENSE /usr/share/licenses/ntgcalls/LICENSE
COPY --from=build /opt/ntgcalls/THIRD_PARTY_NOTICES.md /usr/share/licenses/ntgcalls/THIRD_PARTY_NOTICES.md
RUN mkdir -p /data && chmod 0700 /data
RUN ldconfig
WORKDIR /app
ENV MTPROTO_SESSION_PATH=/data/musi.session
ENV NTGCALLS_LIBRARY=/usr/local/lib/libntgcalls.so
ENV HTTP_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["musi"]
