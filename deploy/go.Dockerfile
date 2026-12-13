FROM golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd cmd
COPY internal internal
COPY db db
COPY prompts prompts
COPY content content
ARG COMMAND
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -mod=readonly -trimpath -o /service ./cmd/${COMMAND}

FROM debian:bookworm-slim@sha256:e67eeead736ff7bbe258ef088bff683635c561b1fcfefad0806c1df4ab49ce0e AS stockfish
ADD --checksum=sha256:9defc0d4e55d49c65a6d042f3e571a39fcea499ade6dbe741b53b8c65e03611f https://github.com/official-stockfish/Stockfish/releases/download/sf_19/stockfish-linux-x86-64-universal.tar.gz /sf.tgz
RUN tar -xzf /sf.tgz -C /opt && echo "0f83d24cc46d2c66c60f16001af5444873bc112b7d028594513426894c12da19  /opt/stockfish/stockfish-linux-x86-64-universal" | sha256sum -c -

FROM gcr.io/distroless/base-debian13:nonroot@sha256:90ec1ffea069bc956aefca8e868eaf22db7126950e25fc63913c07a5c518ec75 AS engine
COPY --from=stockfish /opt/stockfish /opt/stockfish
COPY --from=build /service /service
USER 65532:65532
ENTRYPOINT ["/service"]

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /service /service
ENTRYPOINT ["/service"]
