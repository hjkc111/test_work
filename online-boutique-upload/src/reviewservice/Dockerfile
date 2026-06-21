FROM busybox:latest
COPY reviewservice /usr/local/bin/reviewservice
RUN mkdir -p /data
EXPOSE 50056
ENTRYPOINT ["/usr/local/bin/reviewservice"]
