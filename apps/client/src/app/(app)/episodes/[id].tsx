import { Link, useLocalSearchParams, useRouter } from "expo-router";
import { ActivityIndicator, ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { useEpisode } from "@/api/queries";
import type { TEpisodeDetails } from "@/api/types";
import Button from "@/components/Button";
import Cover from "@/components/Cover";
import DownloadMark from "@/components/DownloadMark";
import EpisodeMenu from "@/components/EpisodeMenu";
import FormattedText from "@/components/FormattedText";
import IconButton from "@/components/IconButton";
import Message from "@/components/Message";
import Text, { FONTS } from "@/components/Text";
import { formatDate, formatDuration } from "@/format";
import { plainText } from "@/html";
import { usePageTitle } from "@/pageTitle";
import { playback } from "@/player/playback";
import { toTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { useColors, useIsWide } from "@/theme";

export default function Episode() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const colors = useColors();
  const insets = useSafeAreaInsets();
  const isWide = useIsWide();
  const router = useRouter();
  const { data: episode, error } = useEpisode(id);
  usePageTitle(episode?.title ?? "Episode");

  return (
    <ScrollView
      contentContainerStyle={{
        gap: 20,
        maxWidth: 792,
        padding: isWide ? 36 : 20,
        paddingTop: insets.top + (isWide ? 24 : 8),
      }}
      key={id}
    >
      <View style={{ alignItems: "flex-start", marginLeft: -12 }}>
        <IconButton
          icon="arrow-back"
          label="Back"
          onPress={() => router.canGoBack() ? router.back() : router.replace("/")}
        />
      </View>
      {episode ? <Details episode={episode} />
        : error ? <Message error={error} />
        : <ActivityIndicator color={colors.accent} />}
    </ScrollView>
  );
}

function Details({ episode }: { episode: TEpisodeDetails }) {
  const colors = useColors();
  const isWide = useIsWide();
  const track = toTrack(episode);
  const isCurrent = playback.use((state) => state.track?.id === track.id);
  const isPlaying = playback.use((state) => isCurrent && state.playing);
  const saved = progress.use((state) => state.episodes[track.id]);
  const left = track.duration - (saved?.position ?? 0);
  const time = saved?.played ? "Played"
    : left <= 0 ? ""
    : saved?.position ? `${formatDuration(left)} left`
    : formatDuration(track.duration);
  return (
    <>
      <View style={{ alignItems: "center", flexDirection: "row", gap: isWide ? 24 : 16 }}>
        <Cover path={`/episodes/${track.id}/cover`} radius={14} size={isWide ? 160 : 96} title={track.podcastTitle} url={track.artworkUrl} />
        <View style={{ flex: 1, gap: 4 }}>
          <Link
            href={{ pathname: "/podcasts/[id]", params: { id: track.podcastId } }}
            style={{ color: colors.accent, fontFamily: FONTS.semibold, fontSize: 16 }}
          >
            {track.podcastTitle}
          </Link>
          <Text color="dim" size={14}>{[formatDate(episode.published_at), time].filter(Boolean).join(", ")}</Text>
        </View>
      </View>
      <Text role="heading" size={isWide ? 32 : 24} weight="bold">{track.title}</Text>
      <View style={{ alignItems: "center", flexDirection: "row", gap: 8 }}>
        <Button
          icon={isPlaying ? "pause" : "play-arrow"}
          label={isPlaying ? "Pause" : saved?.position && !saved.played ? "Resume" : "Play"}
          onPress={() => isCurrent ? playback.toggle() : playback.playTrack(track)}
        />
        <EpisodeMenu track={track} />
        <DownloadMark episodeId={track.id} />
      </View>
      {plainText(episode.description) === ""
        ? <Text color="dim">{"This episode doesn't have show notes."}</Text>
        : <FormattedText html={episode.description} />}
    </>
  );
}
