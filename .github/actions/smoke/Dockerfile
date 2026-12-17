FROM alpine:3.22
RUN apk add --no-cache curl
COPY smoke.sh /smoke.sh
ENTRYPOINT ["sh", "/smoke.sh"]
