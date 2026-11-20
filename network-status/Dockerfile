FROM docker.friedmicro-lab.org/base-slim
ARG ARTIFACT_PREFIX=""
ADD http://venom-artifacts.s3.friedmicro-lab.org/${ARTIFACT_PREFIX}networkstatus/service/artifact.tar.gz /artifact.tar.gz
RUN tar xzf /artifact.tar.gz -C / && rm /artifact.tar.gz && mv /poller /usr/local/bin/poller
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/poller"]
