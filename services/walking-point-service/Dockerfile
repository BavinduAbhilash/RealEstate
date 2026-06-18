FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/walking-point-service ./services/walking-point-service/cmd/walking-point-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/walking-point-service /walking-point-service
EXPOSE 8086
ENTRYPOINT ["/walking-point-service"]

