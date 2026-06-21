FROM busybox:latest
COPY inventoryservice /usr/local/bin/inventoryservice
RUN mkdir -p /data
EXPOSE 50054
ENTRYPOINT ["/usr/local/bin/inventoryservice"]
