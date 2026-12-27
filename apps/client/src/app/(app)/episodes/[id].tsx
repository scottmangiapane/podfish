import { Link, useLocalSearchParams, useRouter } from "expo-router";
import { ScrollView, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { useEpisode } from "@/api/episodes";
import type { TEpisodeDetails } from "@/api/types";
import BackButton from "@/components/BackButton";
import Button from "@/components/Button";
import CoverHeader from "@/components/CoverHeader";
import DownloadMark from "@/components/DownloadMark";
import EpisodeMenu from "@/components/EpisodeMenu";
import FormattedText from "@/components/FormattedText";
import LoadStatus from "@/components/LoadStatus";
import SaveMark from "@/components/SaveMark";
import Text, { FONTS } from "@/components/Text";
import { formatDate, formatDuration } from "@/format";
import { plainText } from "@/html";
import { usePageTitle } from "@/pageTitle";
import { playback } from "@/player/playback";
import { toTrack } from "@/player/Player";
import { progress } from "@/player/progress";
import { useColors, useIsWide, usePagePadding } from "@/theme";

export default function Episode() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const insets = useSafeAreaInsets();
  const isWide = useIsWide();
  const padding = usePagePadding();
  const router = useRouter();
  const query = useEpisode(id);
  const episode = query.data;
  usePageTitle(episode?.title ?? "Episode");

  return (
    <ScrollView
      contentContainerStyle={{
        gap: 20,
        maxWidth: 792,
        padding,
        paddingTop: insets.top + (isWide ? 24 : 12),
      }}
      key={id}
    >
      <BackButton onPress={() => router.canGoBack() ? router.back() : router.replace("/")} />
      {episode ? <Details episode={episode} /> : <LoadStatus query={query} />}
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
      <CoverHeader path={`/episodes/${track.id}/cover`} title={track.podcastTitle} url={track.artworkUrl}>
        <Link
          href={{ pathname: "/podcasts/[id]", params: { id: track.podcastId } }}
          style={{ color: colors.accent, fontFamily: FONTS.semibold, fontSize: 16 }}
        >
          {track.podcastTitle}
        </Link>
        <Text color="dim" size={14}>{[formatDate(episode.published_at), time].filter(Boolean).join(", ")}</Text>
        {episode.in_feed === false && <Text color="dim" size={14}>No longer in the feed</Text>}
      </CoverHeader>
      <Text role="heading" size={isWide ? 32 : 24} weight="bold">{track.title}</Text>
      <View style={{ alignItems: "center", flexDirection: "row", gap: 8 }}>
        <Button
          icon={isPlaying ? "pause" : "play-arrow"}
          label={isPlaying ? "Pause" : saved?.position && !saved.played ? "Resume" : "Play"}
          onPress={() => isCurrent ? playback.toggle() : playback.playTrack(track)}
        />
        <EpisodeMenu track={track} />
        <DownloadMark episodeId={track.id} />
        <SaveMark state={episode.save_state} />
      </View>
      {plainText(episode.description) === ""
        ? <Text color="dim">{"This episode doesn't have show notes."}</Text>
        : <FormattedText html={episode.description} />}
    </>
  );
}
