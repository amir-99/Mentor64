FROM postgres:17-alpine@sha256:69bacad2d537e24ac7f3e54cf875c3f0c2e8a985a40db3f63d27ab777748cd67
# The normal entrypoint uses gosu only when started as root.
RUN unlink /usr/local/bin/gosu
USER postgres
