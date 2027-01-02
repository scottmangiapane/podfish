<img src="apps/client/assets/favicon.png" alt="" width="96">

# Podfish

A free, self-hostable podcast app for Android and web.

- `apps/api`: Go server for accounts, subscriptions, and episodes. It also serves the web app.
- `apps/client`: Expo app for Android and web. Episodes can be downloaded on Android.

## Run it

You need [Docker](https://docs.docker.com/get-started/get-docker/) and Git. There's no ready-made version to download yet, so this builds the app, which takes a few minutes:

    git clone https://github.com/scottmangiapane/podfish.git
    cd podfish
    docker compose up --build -d

Then find the link for creating the admin account:

    docker compose logs api

After that, the app is at http://localhost:8080. To add more people, open the "You" page and choose "People and invites".

Settings, such as the port, are optional. To change them, copy `.env.example` to `.env`, then run `docker compose up -d`.

If the admin gets locked out:

    docker compose exec api api reset-password <username>

## Use it from other devices

The server doesn't handle encryption itself, so put a reverse proxy with HTTPS in front of it. For example, this is all [Caddy](https://caddyserver.com) needs if it runs on the same computer:

    podcasts.example.com {
        reverse_proxy localhost:8080
    }

Other proxies work too, as long as they send the `X-Forwarded-For` header. Then add these to `.env`:

    PUBLIC_URL=https://podcasts.example.com
    TRUSTED_PROXIES=172.16.0.0/12

- `PUBLIC_URL` is the address people use. Invite links and secure sign-in depend on it.
- `TRUSTED_PROXIES` is where the proxy's requests come from, so that the limit on sign-in attempts applies to each visitor instead of everyone at once. The range above covers most Docker setups. To check it, open the app from another device and look for that device's address in `docker compose logs api`.

Apply the changes:

    docker compose up -d

If your proxy is on another computer, also set `ADDRESS=0.0.0.0:8080` in `.env`. Without a proxy, that lets you use the app on your home network at `http://<address>:8080`, but passwords are sent unencrypted, so don't open it to the internet that way.

## Find podcasts

Podcasts can always be added by RSS link or imported from another app. To also search for them and see what's popular, sign up for a free key at [Podcast Index](https://api.podcastindex.org), an open podcast directory. They'll email you the key and its secret. Then add both to `.env` and run `docker compose up -d`:

    PODCAST_INDEX_KEY='your key'
    PODCAST_INDEX_SECRET='your secret'

Keep the quotes, since the secret can have symbols in it. The key stays on your server. Podcast Index sees what's searched for, but not who searched. The first time the server starts with a key, it takes a few minutes to download the covers of popular podcasts, which use about 40 MB. It only checks for new ones after that.

## Save podcasts on the server

Podcasts sometimes remove old episodes. To keep a copy, open the options of a podcast or an episode and choose what to save on the server. Everyone who follows the podcast can then play it, even if the original is gone.

Admins can do this, along with people they trust under "People and invites". The "Storage" page shows what's saved and how much space it uses.

The files go in the `podcasts` folder next to `compose.yaml`, with readable names. Each podcast also gets its original images and a `podfish.json` with its details, in [a format that other apps can use](docs/archives.md). That includes the address of its feed, so be careful about sharing the folder if you have private podcasts. To keep them somewhere else, such as a network drive, set this in `.env` and run `docker compose up -d`:

    PODCASTS_DIR=/mnt/nas/podcasts

The server runs as user 1000. If the "Storage" page says that it can't write to the folder, this usually fixes it:

    sudo chown 1000 /mnt/nas/podcasts

Saving pauses when less than 5 GB is free.

If a feed is gone, or only says that a subscription has ended, open the podcast's options and choose "Stop checking this feed". What's there stays. If you subscribe to it again and get a different link, switch to that. It shows what will change and asks first:

    docker compose exec api api change-feed "Podcast title" <new address>

While a feed isn't being checked, you can also give the podcast another cover:

    docker compose run --rm -v /path/to/cover.jpg:/cover:ro api api change-cover "Podcast title" /cover

To bring in podcasts that you downloaded with something else, see [Podcast archives](docs/archives.md).

## Update it

Make a backup first, in case something goes wrong:

    git pull
    docker compose up --build -d

## Back it up

Accounts, subscriptions, queues, and listening history only exist on your server. To save a copy of them:

    docker compose down
    docker compose run --rm -T api tar -cz -C /data . > backup.tar.gz
    docker compose up -d

This doesn't include episodes that are saved on the server. Those can be large, so copy the `podcasts` folder separately. That matters most for episodes that aren't available anywhere else.

Keep the file somewhere private, on another computer, along with your settings in `.env`. To restore it, here or on a new server, run this. It replaces everything that's there now:

    docker compose down
    docker compose run --rm -T api sh -c 'rm -rf /data/* && tar -xz -C /data' < backup.tar.gz
    docker compose up -d

## Build the Android app

This needs JDK 17 or later (Android Studio includes one):

    cd apps/client
    npm install
    npx expo run:android --variant release

Sign in with your server's address. If it doesn't use HTTPS, start with `http://`.

It's signed with a debug key that anyone can use, which is fine for trying it out. To use your own, create a keystore that has a key named `podfish`, then add its location and password to `apps/client/keystore.properties`, which Git ignores. Android only installs updates that are signed with the same key, so keep a backup:

    storeFile=/path/to/podfish-release-key.jks
    storePassword=

## Develop

You need Go, Node.js, and a C compiler (on a Mac, run `xcode-select --install`).

Run the API with `WEB_ORIGIN=http://localhost:8081`, so that it accepts requests from the development web app:

    cd apps/api && WEB_ORIGIN=http://localhost:8081 go run .
    cd apps/client && npm install && npm run web

Where things are in `apps/api`:

- `controllers`: the endpoints, listed in `router.go`. Each file is about one thing, such as `queue.go`.
- `models` and `database/migrations`: the tables. To change one, add a migration with the next number. Never edit an old one, since servers only run each of them once.
- `feeds`: reading podcasts and their episodes. `worker` checks them for new ones.
- `library`: episodes that are saved on the server.
- `archive` and `importer`: moving podcasts to and from other apps. The format is in [docs](docs/archives.md).
- `commands`: what admins can do from a terminal.
- `covers`: our smaller copies of cover images.
- `directory`: finding podcasts with Podcast Index.
- `httpclient`: every request to somewhere else goes through this, so that nobody can use the server to reach your own network.

Where things are in `apps/client`:

- `src`: what everything shares is at the top, such as the session, the theme, and the layout for different screens.
- `src/app`: the pages. The folders match their addresses, and the ones in parentheses are tabs.
- `src/components`: what the pages are made of. Parts that are used all over are at the top, and the rest are grouped by what they show.
- `src/api`: requests to the server, along with their types.
- `src/player`: playback, the queue, progress, and downloads. These work without a page being open.
- `src/hooks`, `src/covers`, `src/podcasts`: helpers for pages, cover images, and lists of podcasts and episodes.
- `modules`: our own Android code, for what Expo doesn't cover.

Before committing:

    cd apps/api && go vet ./... && go test ./...
    cd apps/client && npx tsc --noEmit && npm run lint && npm test

GitHub runs the same checks on every pull request and every push to `main`.

To browse the API, set `API_DOCS=true` and open http://localhost:8080/api/docs/.

To release a version, change `version` in [app.json](apps/client/app.json), commit it, and push a tag with the same number, such as `v0.1.0`. GitHub then publishes the Docker image and a release with the Android app attached. That's the only place the version is set. To try the Android part without publishing anything, run the "Release" workflow by hand from GitHub's Actions tab.

Before a release, or every few months, update the popular podcasts in Discover:

    node --env-file=.env scripts/update-popular.mjs

This needs a Podcast Index key in `.env` (see [Find podcasts](#find-podcasts)). It chooses active English podcasts from Apple's US charts and saves their Podcast Index IDs in [popular.json](apps/api/directory/popular.json). Look over the changes, then commit them. It isn't part of the build, so building doesn't need a key, and the app and server never contact Apple.

The Android app is signed with two repository secrets: `ANDROID_KEYSTORE`, which is the keystore in Base64, and `ANDROID_KEYSTORE_PASSWORD`.

After changing an endpoint, update [swagger.yaml](apps/api/docs/swagger.yaml):

    cd apps/api
    go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --outputTypes yaml -o docs -g controllers/router.go --parseInternal
