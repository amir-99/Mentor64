FROM node:24-bookworm-slim@sha256:dc26ae92c9fb15cf6b1d63e20f0944b2efe0f115b20e00be48fb23fceb061c54 AS build
WORKDIR /src
COPY web/package*.json ./
RUN npm ci --no-fund --no-audit
COPY web/ ./
RUN npm run build

FROM nginx:1.29.6-alpine@sha256:f46cb72c7df02710e693e863a983ac42f6a9579058a59a35f1ae36c9958e4ce0
COPY deploy/nginx.conf /etc/nginx/nginx.conf
RUN echo "listen 8080;" > /etc/nginx/listen.conf
COPY --from=build /src/dist /usr/share/nginx/html
USER nginx
ENTRYPOINT ["nginx","-g","daemon off;"]
