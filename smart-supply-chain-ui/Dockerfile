FROM node:24-alpine AS build

WORKDIR /src

COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY . .
RUN npm run build

FROM nginx:1.28-alpine

ARG BACKEND_HOST=backend

COPY nginx.conf /etc/nginx/conf.d/default.conf
RUN test -n "$BACKEND_HOST" \
    && printf '%s\n' "$BACKEND_HOST" | grep -Eq '^[A-Za-z0-9.-]+$' \
    && sed -i "s#http://127.0.0.1:8080/#http://${BACKEND_HOST}:8080/#g" /etc/nginx/conf.d/default.conf

COPY --from=build /src/dist/ /usr/share/nginx/html/

EXPOSE 80
