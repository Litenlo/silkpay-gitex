FROM golang:1.27.5 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -o /out/silkpay .

FROM scratch
WORKDIR /app
COPY --from=build /out/silkpay /app/silkpay
USER 65532:65532
ENV SILKPAY_BIND=0.0.0.0
EXPOSE 8080
ENTRYPOINT ["/app/silkpay"]
