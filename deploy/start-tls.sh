#!/bin/sh
set -eu
# Redirect to the configured authority even if a client supplies a foreign Host.
case "$WEB_ORIGIN" in *[!a-zA-Z0-9.:/-]*) exit 1 ;; esac
printf '%s\n' "$WEB_ORIGIN" | grep -Eq '^https://[a-zA-Z0-9.-]+(:[0-9]{1,5})?$'
mkdir -p /tmp/mentor
printf 'server { listen 8080; return 308 %s$request_uri; }\n' "$WEB_ORIGIN" > /tmp/mentor/redirect.conf
nginx -t
exec nginx -g 'daemon off;'
