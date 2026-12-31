import { useState, type ReactNode } from "react";

import CoverRow from "@/components/CoverRow";
import DownloadMark from "@/components/DownloadMark";
import EpisodeSheet from "@/components/EpisodeSheet";
import PlayEpisodeButton from "@/components/PlayEpisodeButton";
import { formatDate, formatDuration } from "@/format";
import type { TTrack } from "@/player/Player";
import { progress, realDuration } from "@/player/progress";

interface TProps {
  children?: ReactNode; // Instead of the play button.
  date?: string;
  showProgress?: boolean;
  track: TTrack;
}

export default function TrackRow({ children, date, showProgress = false, track }: TProps) {
  const [open, setOpen] = useState(false);
  const saved = progress.use((state) => state.episodes[track.id]);
  const duration = realDuration(track.duration, saved);
  const position = saved?.position ?? 0;
  const left = duration - position;
  const time = showProgress && saved?.played ? "Played" : left > 0 && (position > 0 ? `${formatDuration(left)} left` : formatDuration(duration));
  return (
    <>
      <CoverRow
        artworkUrl={track.artworkUrl}
        coverPath={`/episodes/${track.id}/cover`}
        label={`Options for ${track.title}`}
        mark={<DownloadMark episodeId={track.id} />}
        onPress={() => setOpen(true)}
        podcastTitle={track.podcastTitle}
        progress={showProgress && duration > 0 && position > 0 ? position / duration : undefined}
        subtitle={[track.podcastTitle, date && formatDate(date), time].filter(Boolean).join(", ")}
        title={track.title}
      >
        {children ?? <PlayEpisodeButton track={track} />}
      </CoverRow>
      {open && <EpisodeSheet onClose={() => setOpen(false)} showLinks track={track} />}
    </>
  );
}
