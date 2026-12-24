# Podcast app (prototype)

- `apps/client`: Expo app for Android and web
- `apps/server`: Node server that fetches and parses RSS feeds

The server has no accounts yet. It only listens on this computer, so don't expose it.

## Run

    cd apps/server && npm install && npm start
    cd apps/client && npm install && npm run web

For Android, building needs JDK 17 or later (Android Studio includes one):

    cd apps/client && npx expo run:android
