FROM golang:1.27.5-trixie AS build
WORKDIR /src
COPY src/go.mod src/go.sum ./
RUN go mod download
COPY src/ .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /draw_server .

FROM scratch
COPY --from=build /draw_server /draw_server
# Número em vez de nome: a imagem não tem /etc/passwd.
USER 65532:65532
EXPOSE 10000
ENTRYPOINT ["/draw_server"]
