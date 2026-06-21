FROM busybox:latest
COPY emailservice-go /usr/local/bin/emailservice-go
COPY ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
EXPOSE 8080
ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
ENTRYPOINT ["/usr/local/bin/emailservice-go"]
