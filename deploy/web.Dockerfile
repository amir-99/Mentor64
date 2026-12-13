FROM node:24-bookworm-slim@sha256:dc26ae92c9fb15cf6b1d63e20f0944b2efe0f115b20e00be48fb23fceb061c54 AS build
WORKDIR /src
COPY web/package*.json ./
RUN npm ci --no-fund --no-audit
COPY web/ ./
RUN npm run build

FROM nginx:1.31.11-alpine-slim@sha256:16e1ee2677b0d3bd86f318c5d92e53e77fd84ee60a51313f712b805367059865
RUN apk add --no-cache busybox=1.37.0-r32 busybox-binsh=1.37.0-r32 ssl_client=1.37.0-r32
COPY deploy/nginx.conf /etc/nginx/nginx.conf
RUN echo "listen 8080;" > /etc/nginx/listen.conf
COPY --from=build /src/dist /usr/share/nginx/html
USER nginx
ENTRYPOINT ["nginx","-g","daemon off;"]
