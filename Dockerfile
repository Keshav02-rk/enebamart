FROM node:22-alpine AS frontend
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY tsconfig.json vite.config.ts index.html ./
COPY public ./public
COPY src ./src
RUN npm run build

FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY go.mod ./
COPY server ./server
RUN CGO_ENABLED=0 go build -o enebamart ./server

FROM alpine:3.21
WORKDIR /app
RUN adduser -D appuser
COPY --from=frontend /app/dist ./dist
COPY --from=backend /src/enebamart ./enebamart
RUN mkdir -p data && chown -R appuser:appuser /app
USER appuser
ENV PORT=3000
EXPOSE 3000
CMD ["./enebamart"]
