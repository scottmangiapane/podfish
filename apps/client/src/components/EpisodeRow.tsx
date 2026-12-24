import { View } from "react-native";

import type { TEpisode, TPodcast } from "@/api/types";
import IconButton from "@/components/IconButton";
import Text from "@/components/Text";
import { formatDate, formatDuration } from "@/format";
import { playback } from "@/player/playback";
import { useColors } from "@/theme";

interface TProps {
  episode: TEpisode;
  podcast: TPodcast;
}

export default function EpisodeRow({ episode, podcast }: TProps) {
  const colors = useColors();
  const isCurrent = playback.use((state) => state.track?.id === episode.episode_id);
  const isPlaying = playback.use((state) => isCurrent && state.playing);
  // Rounded so that the row only updates once a minute.
  const minutesLeft = playback.use((state) => {
    const position = isCurrent ? state.position : playback.savedPosition(episode.episode_id);
    const duration = (isCurrent && state.duration) || episode.duration;
    return position > 0 && duration > position ? Math.ceil((duration - position) / 60) : 0;
  });

  function play() {
    if (isCurrent) return playback.toggle();
    playback.playTrack({
      id: episode.episode_id,
      podcastId: podcast.podcast_id,
      title: episode.title,
      podcastTitle: podcast.title,
      audioUrl: episode.audio_url,
      artworkUrl: episode.image_url || podcast.image_url,
      duration: episode.duration,
    });
  }

  return (
    <View
      style={{
        alignItems: "center",
        borderColor: colors.line,
        borderTopWidth: 1,
        flexDirection: "row",
        gap: 16,
        paddingVertical: 14,
      }}
    >
      <IconButton
        background={isCurrent ? "accent" : "card"}
        color={isCurrent ? "onAccent" : "accent"}
        icon={isPlaying ? "pause" : "play-arrow"}
        label={`${isPlaying ? "Pause" : "Play"} ${episode.title}`}
        onPress={play}
      />
      <View style={{ flex: 1, gap: 2 }}>
        <Text numberOfLines={2} size={16} weight="semibold">{episode.title}</Text>
        <View style={{ flexDirection: "row", gap: 10 }}>
          <Text color="dim" size={14}>{formatDate(episode.published_at)}</Text>
          {minutesLeft > 0 ? (
            <Text color="accent" size={14} weight="semibold">{formatDuration(minutesLeft * 60)} left</Text>
          ) : episode.duration > 0 && (
            <Text color="dim" size={14}>{formatDuration(episode.duration)}</Text>
          )}
        </View>
      </View>
    </View>
  );
}
