FROM busybox:latest
COPY orderhistoryservice /usr/local/bin/orderhistoryservice
RUN mkdir -p /data
EXPOSE 50053
ENTRYPOINT ["/usr/local/bin/orderhistoryservice"]
