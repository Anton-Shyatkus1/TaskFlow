# Этап 1: сборка React-приложения
FROM node:20-alpine AS frontend-build
WORKDIR /app/frontend
COPY frontend/package*.json ./
RUN npm install
COPY frontend/ ./
RUN npm run build

# Этап 2: сборка Go-сервера
FROM golang:1.23-alpine AS backend-build
WORKDIR /app
COPY backend/go.mod ./backend/
COPY backend/ ./backend/
WORKDIR /app/backend
RUN CGO_ENABLED=0 GOOS=linux go build -o /taskflow .

# Этап 3: итоговый контейнер
FROM alpine:3.20
WORKDIR /app
COPY --from=backend-build /taskflow ./taskflow
COPY --from=frontend-build /app/frontend/dist ./frontend/dist
ENV PORT=8080
EXPOSE 8080
CMD ["./taskflow"]
