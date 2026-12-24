# Podcast app (working title)

A free, self-hostable podcast app for Android and web.

- `apps/api`: Go server for accounts, subscriptions, and episodes. It also serves the web app.
- `apps/client`: Expo app for Android and web. Episodes can be downloaded on Android.

## Run it

    docker compose up --build

The first start prints a link in the logs for creating the admin account. After that, the app is at http://localhost:8080. To add more people, go to your account page and choose "People and invites".

Settings are optional. To change them, copy `apps/api/.env.example` to `apps/api/.env`. If you use another address than localhost, set `PUBLIC_URL` so that invite links work.

If the admin gets locked out:

    docker compose exec api api reset-password <username>

## Build the Android app

This needs JDK 17 or later (Android Studio includes one):

    cd apps/client
    npm install
    npx expo run:android --variant release

Sign in with your server's address. Docker Compose only accepts connections from the same computer, so put a reverse proxy with HTTPS in front of it, or change the port in `compose.yaml` to `8080:8080` to allow your whole network.

## Develop

Run the API with `WEB_ORIGIN=http://localhost:8081`, so that it accepts requests from the development web app:

    cd apps/api && WEB_ORIGIN=http://localhost:8081 go run .
    cd apps/client && npm install && npm run web

Before committing:

    cd apps/api && go vet ./... && go test ./...
    cd apps/client && npx tsc --noEmit && npm run lint && npm test

GitHub runs the same checks on every pull request and every push to `main`.

To browse the API, set `API_DOCS=true` and open http://localhost:8080/api/docs/.

After changing an endpoint, update [swagger.yaml](apps/api/docs/swagger.yaml):

    cd apps/api
    go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --outputTypes yaml -o docs -g controllers/router.go --parseInternal
