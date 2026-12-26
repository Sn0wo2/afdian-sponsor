FROM --platform=$BUILDPLATFORM docker.io/library/alpine AS certs
RUN apk add --no-cache ca-certificates

FROM scratch
COPY --from=certs /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

ARG TARGETPLATFORM
COPY $TARGETPLATFORM/afdian-sponsor /app/afdian-sponsor
WORKDIR /output
USER 65532:65532
ENTRYPOINT ["/app/afdian-sponsor"]
