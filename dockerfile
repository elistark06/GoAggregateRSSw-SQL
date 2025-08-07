FROM golang:1.24.4

WORKDIR /app

# Install zig compiler
RUN apt-get update && apt-get install -y wget xz-utils && \
    wget -q https://ziglang.org/download/0.12.0/zig-linux-x86_64-0.12.0.tar.xz && \
    tar -xf zig-linux-x86_64-0.12.0.tar.xz && \
    mv zig-linux-x86_64-0.12.0 /opt/zig && \
    ln -s /opt/zig/zig /usr/local/bin/zig && \
    rm zig-linux-x86_64-0.12.0.tar.xz && \
    apt-get clean && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./

RUN go mod download

COPY *.go ./
COPY handlers/ ./handlers/
COPY aggregator/ ./aggregator/
COPY db/ ./db/
COPY variables/ ./variables/
COPY rss-aggregator.db ./

ENV GOARCH=amd64

RUN CGO_ENABLED=1 GOOS=linux CC="zig cc -target x86_64-linux" CXX="zig c++ -target x86_64-linux" go build -o /go-aggregate-rss

CMD ["/go-aggregate-rss"]
