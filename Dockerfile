FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum *.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /ci-whatsapp .

FROM alpine:3
LABEL org.opencontainers.image.source=https://github.com/arabybot/ci-whatsapp
LABEL org.opencontainers.image.description="Tell your team on WhatsApp how a CI pipeline ended"
LABEL org.opencontainers.image.licenses=MIT
COPY --from=build /ci-whatsapp /usr/local/bin/ci-whatsapp
ENTRYPOINT ["ci-whatsapp"]
