# Image from a binary built elsewhere (README: "Bez buildu na serveru"), for small servers.
# The build context holds this file and the linux binary `partycockpit`.
FROM gcr.io/distroless/static-debian12:nonroot
COPY partycockpit /partycockpit
ENV PC_ADDR=:8098 PC_DATA_DIR=/data
EXPOSE 8098
ENTRYPOINT ["/partycockpit"]
