import { Link } from "expo-router";
import { View } from "react-native";

import type { TEpisode } from "@/api/types";
import DownloadMark from "@/components/episodes/DownloadMark";
import EpisodeMenu from "@/components/episodes/EpisodeMenu";
import PlayEpisodeButton from "@/components/episodes/PlayEpisodeButton";
import SaveMark from "@/components/episodes/SaveMark";
import Icon from "@/components/Icon";
import Text from "@/components/Text";
import Touchable from "@/components/Touchable";
import { formatDate, formatDuration } from "@/format";
import { playback } from "@/player/playback";
import { toTrack } from "@/player/Player";
import { progress, realDuration } from "@/player/progress";
import { RADIUS, useColors } from "@/theme";

export default function EpisodeRow({ episode }: { episode: TEpisode }) {
  const colors = useColors();
  const track = toTrack(episode);
  const isCurrent = playback.use((state) => state.track?.id === episode.episode_id);
  const isPlaying = playback.use((state) => isCurrent && state.playing);
  const wasPlayed = progress.use((state) => state.episodes[episode.episode_id]?.played ?? false);
  const played = wasPlayed && !isPlaying;
  const savedPosition = progress.use((state) => state.episodes[episode.episode_id]?.position ?? 0);
  const date = formatDate(episode.published_at);
  const savedDuration = progress.use((state) => realDuration(episode.duration, state.episodes[episode.episode_id]));
  // Rounded so that the row only updates once a minute.
  const minutesLeft = playback.use((state) => {
    const position = isCurrent ? state.position : savedPosition;
    const duration = (isCurrent && state.duration) || savedDuration;
    return position > 0 && duration > position ? Math.ceil((duration - position) / 60) : 0;
  });

  return (
    <View
      style={{
        alignItems: "center",
        borderColor: colors.line,
        borderTopWidth: 1,
        flexDirection: "row",
        gap: 16,
        paddingVertical: 12,
      }}
    >
      <PlayEpisodeButton track={track} />
      <Link asChild href={{ pathname: "/episodes/[id]", params: { id: episode.episode_id } }}>
        <Touchable
          accessibilityLabel={`Show notes for ${episode.title}`}
          style={{ borderRadius: RADIUS.medium, flex: 1, gap: 4, margin: -8, padding: 8 }} // Makes room for the highlight.
        >
          <Text color={played ? "dim" : "text"} numberOfLines={2} weight="semibold">{episode.title}</Text>
          <View style={{ alignItems: "center", flexDirection: "row", gap: 8 }}>
            <DownloadMark episodeId={episode.episode_id} />
            <SaveMark state={episode.save_state} />
            {date !== "" && <Text color="dim" size={14}>{date}</Text>}
            {played ? (
              <View style={{ alignItems: "center", flexDirection: "row", gap: 4 }}>
                <Icon color="dim" name="check" size={16} />
                <Text color="dim" size={14}>Played</Text>
              </View>
            ) : minutesLeft > 0 ? (
              <Text color="accent" size={14} weight="semibold">{formatDuration(minutesLeft * 60)} left</Text>
            ) : savedDuration > 0 && (
              <Text color="dim" size={14}>{formatDuration(savedDuration)}</Text>
            )}
          </View>
        </Touchable>
      </Link>
      <EpisodeMenu track={track} />
    </View>
  );
}
