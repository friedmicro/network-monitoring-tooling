FROM docker.friedmicro-lab.org/base AS build
COPY . .
RUN CGO_ENABLED=0 go build -o /out/poller .

FROM docker.friedmicro-lab.org/base-slim
COPY --from=build /out/poller /usr/local/bin/poller
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/poller"]
