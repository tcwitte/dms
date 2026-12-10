FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /dms ./cmd/dms && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /dev-oidc ./cmd/dev-oidc

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /dms /dms
COPY --from=build /dev-oidc /dev-oidc
EXPOSE 8080
ENTRYPOINT ["/dms"]
