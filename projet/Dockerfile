# Étape de compilation : l'image Go complète, jetée ensuite.
FROM golang:1.27-alpine AS build
WORKDIR /src

# Les dépendances d'abord : cette couche reste en cache tant que go.mod ne change pas.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 : binaire 100 % statique, possible car le driver SQLite est en Go pur.
# -trimpath et -ldflags="-s -w" : binaire plus petit, sans chemins locaux ni symboles de debug.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /rdv ./projet/cmd/rdv

# Image finale : distroless, sans shell ni gestionnaire de paquets. Quelques Mo,
# et une surface d'attaque minimale. « nonroot » : le processus ne tourne pas en root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /rdv /rdv
WORKDIR /data
ENV RDV_BASE=/data/rdv.sqlite
EXPOSE 8080
ENTRYPOINT ["/rdv"]
