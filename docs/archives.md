# Podcast archives

Podfish can import podcasts that were downloaded with other tools, including ones whose feeds are gone. Every tool saves them differently, so Podfish only reads one format, and a small script converts your files to it. An AI assistant can write that script if you give it this page and show it your files.

Podfish writes the same format to its own `podcasts` folder, so other apps can read that too.

## The format

Each podcast is a folder with a file named `podfish.json`, next to its audio and images:

```
archive/
  Example Show/
    podfish.json
    cover.jpg
    pilot.mp3
    pilot.jpg
    second.mp3
```

```json
{
  "version": 1,
  "podcast": {
    "title": "Example Show",
    "rss": "https://example.com/feed.xml",
    "check_feed": false,
    "author": "Jane Doe",
    "description": "<p>A show about examples.</p>",
    "cover": "cover.jpg"
  },
  "episodes": [
    {
      "file": "pilot.mp3",
      "title": "Pilot",
      "published": "2015-03-04T09:00:00Z",
      "guid": "abc-123",
      "duration": 1830,
      "description": "<p>The first one.</p>",
      "image": "pilot.jpg"
    },
    {
      "file": "second.mp3",
      "title": "The second one",
      "published": "2015-03-11"
    }
  ]
}
```

There's also a [JSON Schema](podfish.schema.json). Fields that aren't listed here are errors, so that typos don't go unnoticed.

### `podcast`

- `title` (required)
- `rss` (required): the address of its feed, even if it doesn't work anymore. Podfish uses it to recognize the podcast. If it's unknown, use `null`.
- `check_feed`: whether to check the feed for new episodes. It's `true` by default if there's an address. Use `false` if the feed is gone, or if it only says that a subscription has ended.
- `author`, `description` (can have basic HTML), and `cover` (an image file). If the feed works, Podfish uses what's in there instead.

### `episodes`

If any dates are unknown, list the oldest episodes first.

- `file` (required): the audio. MP3, M4A, AAC, Ogg, FLAC, and WAV work, up to 2 GB each.
- `title` (required): as it is in the feed if possible. File names often leave out symbols like `:` and `?`.
- `published` (required): a time with a time zone, like `2015-03-04T09:00:00Z`. If you only know the day, use `2015-03-04`. If it's unknown, use `null`.
- `guid`: the ID that the feed gives the episode. Podfish uses it to recognize episodes.
- `duration`: in whole seconds.
- `description`: show notes, which can have basic HTML.
- `image`: an image file, if it's different from the cover.

Paths are inside of the podcast's folder. Images can be JPEG, PNG, GIF, or WebP. Names of files and folders don't matter, and tags inside of audio files aren't read.

## Writing a converter

These rules are for people and AI assistants alike:

- **Never make up an address, date, or ID.** Use `null`, or leave it out if it's optional. A wrong one can attach audio to the wrong episode.
- Look at real files before deciding how to read their names, and ask about anything that's unclear.
- If the feed still works, compare the files with it. Copy `guid`, `title`, and `published` from the feed for episodes that are in both.
- Don't compare lengths. Ads can make the same episode minutes longer or shorter.
- Dates in file names can be a day off, because of time zones.
- The same episode may be there twice, such as with an older title. Only list one of them.
- Put podcasts with different feeds in different folders, such as a free and an ad-free version.
- Leave the original files as they are, and write to a new folder.
- At the end, list what was left out and anything that was a guess.
- Feed addresses can be private, like passwords. Don't share or publish `podfish.json` if it has one.

Then check the result, fix the problems it reports, and repeat until there are none.

## Checking and importing

Run these in the folder with `compose.yaml`. Podfish can keep running. The first one only checks, and doesn't change anything:

    docker compose run --rm -v /path/to/archive:/import:ro api api import --check /import
    docker compose run --rm -v /path/to/archive:/import:ro api api import /import

The path has to be a full one, and can be a single podcast or a folder of them. The files have to be readable by user 1000. Podfish copies them, so there has to be enough space for both, and the archive is never changed.

The check lists every episode:

- `new`: Podfish doesn't know it, so it will be created.
- `known`: it's in Podfish or in the feed, so the file will be added to it.
- `skipped`: there's nothing to do, such as when it's already saved.

Look over anything that says "Check this". If a podcast has a problem, none of it is imported.

Importing the same archive again is safe. It only adds what's missing, so that's also how to continue after an interruption.

Nobody is subscribed to an imported podcast at first. If it has an address, people can add it like any other podcast. Either way, you can subscribe them:

    docker compose exec api api subscribe <username> "Example Show"

Subscribers can see the address of the feed.

## What Podfish writes

The folder of each saved podcast has a `podfish.json` that Podfish keeps up to date, along with the original images. Podfish never reads them back, so changes to them are lost. Episodes that were saved before Podfish had separate folders for each podcast may be missing from it.
