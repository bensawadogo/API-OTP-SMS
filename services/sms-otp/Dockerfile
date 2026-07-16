# syntax=docker/dockerfile:1

############################
# Stage 1 — builder
############################
# Commentaires : on compile le binaire en multi-stage pour garder une image finale très légère.
FROM golang:1.22-alpine AS builder

WORKDIR /app

# 1) Copie go.mod/go.sum d'abord pour bénéficier du cache Docker
COPY go.mod go.sum ./

# 2) Télécharge les dépendances
RUN go mod download

# 3) Copie le reste du code source
COPY . ./

# 4) Build statique (CGO désactivé) + réduction de taille binaire
RUN CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    go build -ldflags="-w -s" -o /app/sms-otp main.go

############################
# Stage 2 — final
############################
# Commentaires : image minimaliste avec certificats CA pour les appels externes (Twilio/API).
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Binaire compilé depuis le builder
COPY --from=builder /app/sms-otp ./sms-otp

# Création d'un user non-root pour la sécurité
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

# Port exposé
EXPOSE 3001

# HEALTHCHECK : vérifie /health
HEALTHCHECK --interval=30s --timeout=10s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:3001/health || exit 1

# Entrypoint
CMD ["./sms-otp"]

