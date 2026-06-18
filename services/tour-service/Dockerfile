FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/tour-service ./services/tour-service/cmd/tour-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/tour-service /tour-service
EXPOSE 8084
ENTRYPOINT ["/tour-service"]

