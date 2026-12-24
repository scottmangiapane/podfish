# Podcast app (working title)

A free, self-hostable podcast app for Android and web.

- `apps/api`: Go server for accounts, subscriptions, and episodes
- `apps/client`: Expo app for Android and web
- `apps/server`: prototype feed server, still used by the client until it moves to the API

## Run the API

    docker compose up --build

The first start prints a link in the logs for creating the admin account. The app doesn't have a page for that link yet, so for now send its token to `POST /api/v1/auth/sign-up`. All endpoints are listed in [swagger.yaml](apps/api/docs/swagger.yaml).

Settings are optional. To change them, copy `apps/api/.env.example` to `apps/api/.env`.

If the admin gets locked out:

    docker compose exec api api reset-password <username>

## Run the client

    cd apps/server && npm install && npm start
    cd apps/client && npm install && npm run web

For Android, building needs JDK 17 or later (Android Studio includes one):

    cd apps/client && npx expo run:android

## Develop the API

    cd apps/api
    go run .
    go test ./...

After changing an endpoint, update the docs:

    go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --outputTypes yaml -o docs -g controllers/router.go --parseInternal
