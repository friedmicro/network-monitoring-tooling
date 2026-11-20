FROM docker.friedmicro-lab.org/base-slim
ARG ARTIFACT_PREFIX=""
ADD http://venom-artifacts.s3.friedmicro-lab.org/${ARTIFACT_PREFIX}vmwatchdog/service/artifact.tar.gz /artifact.tar.gz
RUN tar xzf /artifact.tar.gz -C / && rm /artifact.tar.gz && mv /vm-watchdog /opt/vm-watchdog

EXPOSE 9090
ENTRYPOINT ["/opt/vm-watchdog"]
