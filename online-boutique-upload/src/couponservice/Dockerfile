FROM busybox:latest
COPY couponservice /usr/local/bin/couponservice
RUN mkdir -p /data
EXPOSE 50057
ENTRYPOINT ["/usr/local/bin/couponservice"]
