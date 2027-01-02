import { useState, type ReactNode } from "react";

import CoverRow from "@/components/CoverRow";
import DownloadMark from "@/components/episodes/DownloadMark";
import EpisodeSheet from "@/components/episodes/EpisodeSheet";
import PlayEpisodeButton from "@/components/episodes/PlayEpisodeButton";
import { coverPaths } from "@/covers/coverSource";
import { formatDate, formatDuration } from "@/format";
import type { TTrack } from "@/player/Player";
import { describeTime, progress, realDuration } from "@/player/progress";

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
  const time = saved?.played && !showProgress ? duration > 0 && formatDuration(duration) : describeTime(track.duration, saved);
  return (
    <>
      <CoverRow
        artworkUrl={track.artworkUrl}
        coverPath={coverPaths.episode(track.id)}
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
