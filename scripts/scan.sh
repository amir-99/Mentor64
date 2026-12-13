#!/bin/sh
# Use a dedicated private cache outside the checkout. Raw reports stay there.
set -eu
umask 077
cache=${SCAN_CACHE:?supply an absolute scanner cache path}
case "$cache" in /*) ;; *) exit 2 ;; esac
test -d "$cache"
scanner=aquasec/trivy:0.69.3@sha256:bcc376de8d77cfe086a917230e818dc9f8528e3c852f7b1aff648949b6258d1c
scan() {
    docker run --rm --network none --user "$(id -u):$(id -g)" --cap-drop ALL \
        -v "$cache:/tmp/cache" "$scanner" image --quiet --cache-dir /tmp/cache \
        --input "/tmp/cache/$name.tar" --skip-db-update --skip-java-db-update --skip-version-check "$@"
}
if [ "${REFRESH_DB:-yes}" = yes ]; then
    docker run --rm --user "$(id -u):$(id -g)" --cap-drop ALL -v "$cache:/tmp/cache" \
        "$scanner" image --cache-dir /tmp/cache --download-db-only
fi
status=0
for name in api engine web postgres migrate worker; do
    id=$(docker inspect -f '{{.Image}}' "$(docker compose ps -aq "$name")")
    echo "$name $id"
    docker image save -o "$cache/$name.tar" "$id"
    scan --scanners vuln,secret --severity CRITICAL,HIGH --format json --exit-code 1 > "$cache/$name.json" || status=1
    scan --format cyclonedx > "$cache/$name.cdx.json"
done
exit "$status"
