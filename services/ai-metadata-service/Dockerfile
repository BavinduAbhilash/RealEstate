FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/ai-metadata-service ./services/ai-metadata-service/cmd/ai-metadata-service

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ai-metadata-service /ai-metadata-service
EXPOSE 8087
ENTRYPOINT ["/ai-metadata-service"]

