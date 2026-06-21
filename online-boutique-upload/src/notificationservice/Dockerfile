FROM busybox:latest
COPY notificationservice /usr/local/bin/notificationservice
RUN mkdir -p /data
EXPOSE 50055
ENTRYPOINT ["/usr/local/bin/notificationservice"]
