FROM scratch
USER 65532:65532
WORKDIR /data
COPY --chmod=0555 blackdagger-linux /blackdagger
COPY --chown=65532:65532 inventory.json /data/inventory.json
EXPOSE 8080
ENTRYPOINT ["/blackdagger","-data","/data","-port","8080","-container","-no-browser"]
