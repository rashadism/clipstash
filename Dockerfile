FROM --platform=$BUILDPLATFORM golang:1.23-alpine AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /clipstash .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /clipstash /clipstash
EXPOSE 8080
ENTRYPOINT ["/clipstash"]
