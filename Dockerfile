FROM golang:1.26.2-alpine AS build

WORKDIR /src

RUN cat > main.go <<'EOF'
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/up", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "cadock demo")
	})

	log.Fatal(http.ListenAndServe(":"+port, mux))
}
EOF

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app main.go

FROM alpine:3.21

RUN adduser -D -H -s /sbin/nologin app

USER app

COPY --from=build /out/app /usr/local/bin/app

ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/app"]
