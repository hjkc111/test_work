FROM busybox:latest
COPY userservice /usr/local/bin/userservice
RUN mkdir -p /data
EXPOSE 50052
ENTRYPOINT ["/usr/local/bin/userservice"]
