FROM docker.friedmicro-lab.org/base AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/vm-watchdog .

FROM docker.friedmicro-lab.org/base-slim
COPY --from=build /out/vm-watchdog /out/vm-watchdog

EXPOSE 9090
ENTRYPOINT ["/out/vm-watchdog"]
